package guest

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/text/unicode/norm"
	_ "modernc.org/sqlite"
)

//go:embed migrations/001_guest_sessions.sql
var sessionSchema string

var (
	ErrName    = errors.New("use a display name with 1–24 visible characters")
	ErrSession = errors.New("guest session is missing or expired")
	ErrLimit   = errors.New("guest session capacity reached")
)

const maxSessions = 8192
const Lifetime = 24 * time.Hour

type Session struct {
	ID          string    `json:"guestId"`
	DisplayName string    `json:"displayName"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type Store struct {
	db  *sql.DB
	key []byte
	mu  sync.Mutex
}

func Open(ctx context.Context, sqlitePath, postgresURL string, key []byte) (*Store, error) {
	if len(key) != 32 {
		return nil, errors.New("invalid session verifier key length")
	}
	driver, dsn := "pgx", postgresURL
	if postgresURL == "" {
		driver, dsn = "sqlite", sqlitePath
		if sqlitePath != ":memory:" {
			if err := os.MkdirAll(filepath.Dir(sqlitePath), 0o700); err != nil {
				return nil, err
			}
		}
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(8)
		db.SetMaxIdleConns(2)
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db, key: append([]byte(nil), key...)}, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range strings.Split(sessionSchema, ";") {
		if strings.TrimSpace(statement) != "" {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Create(ctx context.Context, name string, now time.Time) (Session, string, error) {
	name, err := NormalizeName(name)
	if err != nil {
		return Session{}, "", err
	}
	data := make([]byte, 32)
	_, _ = rand.Read(data)
	token := base64.RawURLEncoding.EncodeToString(data)
	expiry := now.Add(Lifetime).UTC().Truncate(time.Millisecond)
	profile := Session{ID: rand.Text(), DisplayName: name, ExpiresAt: expiry}
	// The single service instance serializes capacity checks, including on PostgreSQL.
	s.mu.Lock()
	defer s.mu.Unlock()
	result, err := s.db.ExecContext(ctx, `INSERT INTO guest_sessions (id, verifier, display_name, expires_at)
		SELECT $1, $2, $3, $4 WHERE (SELECT COUNT(*) FROM guest_sessions) < $5`,
		profile.ID, s.verifier(token), name, expiry.UnixMilli(), maxSessions)
	if err != nil {
		return Session{}, "", err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return Session{}, "", err
	}
	if count == 0 {
		return Session{}, "", ErrLimit
	}
	return profile, token, nil
}

func (s *Store) Recover(ctx context.Context, token string, now time.Time) (Session, error) {
	if len(token) != 43 {
		return Session{}, ErrSession
	}
	var guest Session
	var expiry int64
	err := s.db.QueryRowContext(ctx, `SELECT id, display_name, expires_at FROM guest_sessions WHERE verifier = $1 AND expires_at > $2`,
		s.verifier(token), now.UnixMilli()).Scan(&guest.ID, &guest.DisplayName, &expiry)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrSession
	}
	if err != nil {
		return Session{}, err
	}
	guest.ExpiresAt = time.UnixMilli(expiry).UTC()
	return guest, nil
}

func (s *Store) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM guest_sessions WHERE expires_at <= $1`, now.UnixMilli())
	return err
}

func (s *Store) verifier(token string) string {
	digest := hmac.New(sha256.New, s.key)
	_, _ = digest.Write([]byte("ryevo/session/v1\x00" + token))
	return base64.RawURLEncoding.EncodeToString(digest.Sum(nil))
}

// NormalizeName applies the public display-name policy to a guest or computer.
func NormalizeName(name string) (string, error) {
	if !utf8.ValidString(name) {
		return "", ErrName
	}
	name = norm.NFC.String(strings.TrimSpace(name))
	if n := utf8.RuneCountInString(name); n == 0 || n > 24 {
		return "", ErrName
	}
	for _, char := range name {
		if !unicode.IsPrint(char) {
			return "", ErrName
		}
	}
	return name, nil
}

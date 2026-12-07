package guest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteSessionRecovery(t *testing.T) {
	testRecovery(t, filepath.Join(t.TempDir(), "guests.sqlite"), "")
}

func TestPostgresSessionRecovery(t *testing.T) {
	dsn := os.Getenv("RYEVO_TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("PostgreSQL test database not configured")
	}
	testRecovery(t, "", dsn)
}

func testRecovery(t *testing.T, path, dsn string) {
	t.Helper()
	ctx := context.Background()
	key := make([]byte, 32)
	now := time.Now().UTC().Truncate(time.Millisecond)
	store, err := Open(ctx, path, dsn, key)
	if err != nil {
		t.Fatal(err)
	}
	first, token, err := store.Create(ctx, "  Cafe\u0301  ", now)
	if err != nil || first.DisplayName != "Café" {
		t.Fatalf("create = %v, %v", first, err)
	}
	second, _, err := store.Create(ctx, "Café", now)
	if err != nil || first.ID == second.ID {
		t.Fatal("duplicate display names must get distinct identities")
	}
	var verifier string
	if err := store.db.QueryRowContext(ctx, "SELECT verifier FROM guest_sessions WHERE id = $1", first.ID).Scan(&verifier); err != nil || verifier == token {
		t.Fatal("store must persist a verifier rather than the session token")
	}
	for _, name := range []string{"   ", "bad\u0000name", "control\u202Ename", string(make([]rune, 25))} {
		if _, _, err := store.Create(ctx, name, now); !errors.Is(err, ErrName) {
			t.Fatalf("invalid nickname accepted: %q", name)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, path, dsn, key)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if recovered, err := store.Recover(ctx, token, now); err != nil || recovered != first {
		t.Fatalf("session recovery failed: %v, %v", recovered, err)
	}
	if _, err := store.Recover(ctx, token, first.ExpiresAt); !errors.Is(err, ErrSession) {
		t.Fatalf("session usable at expiry: %v", err)
	}
	if err := store.DeleteExpired(ctx, first.ExpiresAt); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Recover(ctx, token, now); !errors.Is(err, ErrSession) {
		t.Fatal("expired session was not deleted")
	}
}

package lobby

import (
	"context"
	"crypto/rand"
	"strings"
	"sync"
	"time"

	"ryevo/internal/guest"
)

const (
	Player       = "player"
	Spectator    = "spectator"
	roomCapacity = 16
)

type Game struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	MaxPlayers int    `json:"maxPlayers"`
}

func Catalog() []Game {
	return []Game{{"tic-tac-toe", "Tic-Tac-Toe", 2}, {"connect-four", "Connect Four", 2}, {"trivia", "Multiplayer Trivia", 8}}
}

func maxPlayers(key string) int {
	for _, game := range Catalog() {
		if game.Key == key {
			return game.MaxPlayers
		}
	}
	return 0
}

type Settings struct {
	GameKey        string `json:"gameKey"`
	PlayerLimit    int    `json:"playerLimit"`
	SpectatorLimit int    `json:"spectatorLimit"`
}

func (s Settings) valid() bool {
	return s.PlayerLimit >= 2 && s.PlayerLimit <= maxPlayers(s.GameKey) &&
		s.SpectatorLimit >= 1 && s.SpectatorLimit <= roomCapacity-s.PlayerLimit
}

type Invite struct {
	Code string `json:"roomCode"`
	URL  string `json:"inviteUrl"`
}

type Admission struct {
	RoomID   string  `json:"roomId"`
	MemberID string  `json:"memberId"`
	Role     string  `json:"role"`
	Phase    string  `json:"phase"`
	Invite   *Invite `json:"invitation,omitempty"`
}

type Options struct {
	Grace, Idle time.Duration
	MaxRooms    int
	Now         func() time.Time
}

type Registry struct {
	mu                   sync.Mutex
	options              Options
	rooms, codes, tokens map[string]*room
	creations            map[string]*room
	ctx                  context.Context
	cancel               context.CancelFunc
	wg                   sync.WaitGroup
}

func NewRegistry(options Options) *Registry {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.MaxRooms == 0 {
		options.MaxRooms = 128
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Registry{options: options, ctx: ctx, cancel: cancel,
		rooms: make(map[string]*room), codes: make(map[string]*room), tokens: make(map[string]*room), creations: make(map[string]*room)}
}

func (r *Registry) Close() {
	r.mu.Lock()
	r.cancel()
	r.mu.Unlock()
	r.wg.Wait()
}

type CreateOptions struct {
	GameKey  string `json:"gameKey"`
	HostMode string `json:"hostMode"`
}

func (r *Registry) Create(ctx context.Context, who guest.Session, key string, options CreateOptions) (Admission, bool, error) {
	role := Player
	switch options.HostMode {
	case "play":
	case "spectate":
		role = Spectator
	default:
		return Admission{}, false, ErrInvalid
	}
	settings := Settings{GameKey: options.GameKey, PlayerLimit: maxPlayers(options.GameKey), SpectatorLimit: 8}
	if !ValidRequestID(key) || !settings.valid() {
		return Admission{}, false, ErrInvalid
	}
	now := r.options.Now()
	if !now.Before(who.ExpiresAt) {
		return Admission{}, false, ErrSession
	}
	receipt := who.ID + "/" + key
	r.mu.Lock()
	if old := r.creations[receipt]; old != nil {
		r.mu.Unlock()
		if old.created != options {
			return Admission{}, false, ErrConflict
		}
		result, err := call(ctx, old, func(s *state, _ time.Time) (Admission, error) {
			m := s.members[who.ID]
			if m == nil {
				return Admission{}, ErrUnavailable
			}
			return s.admission(m, true), nil
		})
		return result, false, err
	}
	if r.ctx.Err() != nil || ctx.Err() != nil || len(r.rooms) >= r.options.MaxRooms {
		r.mu.Unlock()
		return Admission{}, false, ErrLimit
	}
	code := roomCode()
	for r.codes[code] != nil {
		code = roomCode()
	}
	owner := &room{id: rand.Text(), code: code, token: rand.Text(), receipt: receipt, created: options,
		mailbox: make(chan work, 64), done: make(chan struct{})}
	s := &state{owner: owner, options: r.options, settings: settings, members: make(map[string]*member),
		removed: make(map[string]bool), stream: rand.Text(), revision: 1, emptyUntil: now.Add(r.options.Idle)}
	m := s.admit(who, role, now)
	s.host = m.id
	result := s.admission(m, true)
	r.rooms[owner.id], r.codes[owner.code], r.tokens[owner.token], r.creations[receipt] = owner, owner, owner, owner
	r.wg.Add(1)
	go r.run(owner, s)
	r.mu.Unlock()
	return result, true, nil
}

func roomCode() string {
	const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	var random [10]byte
	_, _ = rand.Read(random[:])
	for i := range random {
		random[i] = alphabet[random[i]&31]
	}
	return string(random[:])
}

type JoinOptions struct {
	RoomCode    string `json:"roomCode"`
	InviteToken string `json:"inviteToken"`
	Role        string `json:"role"`
}

func (r *Registry) Join(ctx context.Context, who guest.Session, options JoinOptions) (Admission, error) {
	code := strings.ToUpper(strings.TrimSpace(options.RoomCode))
	if (code == "") == (options.InviteToken == "") || !validRole(options.Role) {
		return Admission{}, ErrInvalid
	}
	r.mu.Lock()
	owner := r.codes[code]
	if code == "" {
		owner = r.tokens[options.InviteToken]
	}
	r.mu.Unlock()
	return call(ctx, owner, func(s *state, now time.Time) (Admission, error) {
		if !now.Before(who.ExpiresAt) {
			return Admission{}, ErrSession
		}
		if s.removed[who.ID] {
			return Admission{}, ErrUnavailable
		}
		if m := s.members[who.ID]; m != nil {
			return s.admission(m, false), nil
		}
		if s.full(options.Role) {
			return Admission{}, ErrFull
		}
		m := s.admit(who, options.Role, now)
		if m.role == Player {
			s.resetReady()
		}
		s.publish(now)
		return s.admission(m, false), nil
	})
}

func validRole(role string) bool { return role == Player || role == Spectator }

func (r *Registry) Lookup(id string) *room {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rooms[id]
}

type room struct {
	id, code, token, receipt string
	created                  CreateOptions
	mailbox                  chan work
	done                     chan struct{}
}

type work struct {
	ctx   context.Context
	apply func(*state, time.Time)
}

func call[T any](ctx context.Context, owner *room, fn func(*state, time.Time) (T, error)) (T, error) {
	var zero T
	if owner == nil {
		return zero, ErrUnavailable
	}
	type result struct {
		value T
		err   error
	}
	reply := make(chan result, 1)
	select {
	case <-owner.done:
		return zero, ErrUnavailable
	default:
	}
	select {
	case owner.mailbox <- work{ctx, func(s *state, now time.Time) { v, err := fn(s, now); reply <- result{v, err} }}:
	case <-owner.done:
		return zero, ErrUnavailable
	case <-ctx.Done():
		return zero, ctx.Err()
	default:
		return zero, ErrBusy
	}
	select {
	case x := <-reply:
		return x.value, x.err
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-owner.done:
		select {
		case x := <-reply:
			return x.value, x.err
		default:
			return zero, ErrUnavailable
		}
	}
}

func (r *Registry) run(owner *room, s *state) {
	defer r.wg.Done()
	defer func() {
		close(owner.done)
		for _, m := range s.members {
			if m.peer != nil {
				m.peer.Stop(s.closeCode, s.closeReason)
			}
		}
		r.mu.Lock()
		delete(r.rooms, owner.id)
		delete(r.codes, owner.code)
		delete(r.tokens, owner.token)
		delete(r.creations, owner.receipt)
		r.mu.Unlock()
	}()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for s.closeCode == 0 {
		select {
		case <-r.ctx.Done():
			s.close(CloseRetry, "Server is restarting")
		case <-ticker.C:
			s.expire(r.options.Now())
		case request := <-owner.mailbox:
			now := r.options.Now()
			s.expire(now)
			if s.closeCode == 0 && request.ctx.Err() == nil {
				request.apply(s, now)
			}
		}
	}
}

package lobby

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/guest"
)

const (
	Player       = "player"
	Spectator    = "spectator"
	roomCapacity = 16
)

type Game struct {
	game.Definition
	Playable bool `json:"playable"`
}

var previewGames = []game.Definition{
	{Key: "tic-tac-toe", Name: "Tic-Tac-Toe", MinPlayers: 2, MaxPlayers: 2},
	{Key: "connect-four", Name: "Four in a Row", MinPlayers: 2, MaxPlayers: 2},
	{Key: "trivia", Name: "Multiplayer Trivia", MinPlayers: 2, MaxPlayers: 12},
}

func (r *Registry) Catalog() []Game {
	catalog := make([]Game, 0, len(previewGames))
	for _, preview := range previewGames {
		if r.options.Games.Lookup(preview.Key) == nil {
			preview.Availability = game.ComingSoon
			catalog = append(catalog, Game{Definition: preview})
		}
	}
	for _, definition := range r.options.Games.Definitions() {
		catalog = append(catalog, Game{Definition: definition, Playable: definition.Availability == game.Available})
	}
	return catalog
}

func (o Options) definition(key string) game.Definition {
	if module := o.Games.Lookup(key); module != nil {
		return module.Definition()
	}
	if key == "" {
		return game.Definition{MinPlayers: 1, MaxPlayers: game.MaxPlayers}
	}
	for _, preview := range previewGames {
		if preview.Key == key {
			return preview
		}
	}
	return game.Definition{}
}

type Settings struct {
	GameKey        string          `json:"gameKey"`
	PlayerLimit    int             `json:"playerLimit"`
	SpectatorLimit int             `json:"spectatorLimit"`
	GameOptions    json.RawMessage `json:"gameOptions,omitempty"`
}

func (o Options) configure(s Settings) (Settings, error) {
	if module := o.Games.Lookup(s.GameKey); module != nil && !module.Playable() {
		return Settings{}, ErrNoGame
	}
	d := o.definition(s.GameKey)
	if s.PlayerLimit < d.MinPlayers || s.PlayerLimit > d.MaxPlayers || d.MaxPlayers == 0 ||
		s.SpectatorLimit < 1 || s.SpectatorLimit > roomCapacity-s.PlayerLimit {
		return Settings{}, ErrInvalid
	}
	if module := o.Games.Lookup(s.GameKey); module != nil {
		options, err := module.Settings(s.GameOptions)
		if err != nil {
			return Settings{}, ErrInvalid
		}
		s.GameOptions = options
	} else if len(s.GameOptions) != 0 {
		return Settings{}, ErrInvalid
	}
	return s, nil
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
	Practice bool    `json:"practice,omitempty"`
}

type Options struct {
	Grace, Idle             time.Duration
	Countdown               time.Duration
	MaxRooms                int
	Now                     func() time.Time
	Games                   *game.Registry
	ComputerSearchPerSecond time.Duration
}

type Registry struct {
	mu                   sync.Mutex
	options              Options
	rooms, codes, tokens map[string]*room
	creations            map[string]*room
	ctx                  context.Context
	cancel               context.CancelFunc
	wg                   sync.WaitGroup
	computers            *bot.Pool
}

func NewRegistry(options Options) *Registry {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.MaxRooms == 0 {
		options.MaxRooms = 128
	}
	if options.Countdown <= 0 {
		options.Countdown = 3 * time.Second
	}
	ctx, cancel := context.WithCancel(context.Background())
	registry := &Registry{options: options, ctx: ctx, cancel: cancel,
		rooms: make(map[string]*room), codes: make(map[string]*room), tokens: make(map[string]*room), creations: make(map[string]*room)}
	for _, definition := range options.Games.Definitions() {
		if len(definition.ComputerDifficulties) != 0 {
			registry.computers = bot.NewPool(ctx, options.ComputerSearchPerSecond)
			break
		}
	}
	return registry
}

func (r *Registry) Close() {
	r.mu.Lock()
	r.cancel()
	r.mu.Unlock()
	r.wg.Wait()
	if r.computers != nil {
		r.computers.Close()
	}
}

type CreateOptions struct {
	GameKey  string        `json:"gameKey"`
	HostMode string        `json:"hostMode"`
	Practice *bot.Settings `json:"practice,omitempty"`
}

func (o CreateOptions) sameAs(other CreateOptions) bool {
	if o.GameKey != other.GameKey || o.HostMode != other.HostMode {
		return false
	}
	if o.Practice == nil || other.Practice == nil {
		return o.Practice == other.Practice
	}
	return *o.Practice == *other.Practice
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
	if module := r.options.Games.Lookup(options.GameKey); module != nil && !module.Playable() {
		return Admission{}, false, ErrNoGame
	}
	definition := r.options.definition(options.GameKey)
	playerLimit, spectatorLimit := definition.MaxPlayers, min(8, roomCapacity-definition.MaxPlayers)
	if options.Practice != nil {
		if role != Player || options.GameKey == "" || definition.MinPlayers < 2 {
			return Admission{}, false, ErrPractice
		}
		settings, err := r.options.computerSettings(options.GameKey, *options.Practice)
		if err != nil {
			return Admission{}, false, err
		}
		options.Practice = &settings
		playerLimit, spectatorLimit = definition.MinPlayers, 1
	}
	settings, err := r.options.configure(Settings{
		GameKey: options.GameKey, PlayerLimit: playerLimit, SpectatorLimit: spectatorLimit,
	})
	if !ValidRequestID(key) || err != nil {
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
		if !old.created.sameAs(options) {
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
	owner := &room{id: rand.Text(), receipt: receipt, created: options,
		mailbox: make(chan work, 64), wake: make(chan struct{}, 1), done: make(chan struct{})}
	if r.computers != nil {
		owner.decisions = make(chan computerDecision, game.MaxPlayers)
	}
	s := &state{owner: owner, options: r.options, settings: settings, members: make(map[string]*member),
		removed: make(map[string]bool), stream: rand.Text(), revision: 1, emptyUntil: now.Add(r.options.Idle)}
	m := s.admit(who, role, now)
	s.host = m.id
	if options.Practice == nil {
		owner.code = roomCode()
		for r.codes[owner.code] != nil {
			owner.code = roomCode()
		}
		owner.token = rand.Text()
		r.codes[owner.code], r.tokens[owner.token] = owner, owner
	} else {
		for range playerLimit - 1 {
			s.admitComputer(*options.Practice)
		}
	}
	result := s.admission(m, true)
	r.rooms[owner.id], r.creations[receipt] = owner, owner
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
		role := options.Role
		if s.match != nil {
			role = Spectator
		}
		if s.full(role) {
			return Admission{}, ErrFull
		}
		m := s.admit(who, role, now)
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
	wake                     chan struct{}
	done                     chan struct{}
	decisions                chan computerDecision
}

func (r *room) notify() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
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
		s.cancelComputers()
		if s.match != nil {
			s.match.Close()
		}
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
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for s.closeCode == 0 {
		if s.computerCount != 0 && s.updateComputers(r.ctx, r.computers, r.options.Now()) {
			s.publishProgress(r.options.Now())
			continue
		}
		timer.Stop()
		var alarm <-chan time.Time
		when, _ := s.nextExpiry()
		when = earliest(when, s.progressDue)
		if when = earliest(when, s.nextComputerWake()); !when.IsZero() {
			timer.Reset(when.Sub(r.options.Now()))
			alarm = timer.C
		}
		select {
		case <-r.ctx.Done():
			s.close(CloseRetry, "Server is restarting")
		case <-alarm:
			s.expire(r.options.Now())
		case <-owner.wake:
			s.expire(r.options.Now())
		case decision := <-owner.decisions:
			now := r.options.Now()
			s.expire(now)
			if s.closeCode == 0 {
				changed := s.applyComputer(decision, now)
				// Coalesce already completed simultaneous answers into one snapshot.
				for range len(owner.decisions) {
					changed = s.applyComputer(<-owner.decisions, now) || changed
				}
				if changed {
					s.publishProgress(now)
				}
			}
		case request := <-owner.mailbox:
			now := r.options.Now()
			s.expire(now)
			if s.closeCode == 0 && request.ctx.Err() == nil {
				request.apply(s, now)
			}
		}
	}
}

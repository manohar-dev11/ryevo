package httpapi

import (
	"context"
	"crypto/subtle"
	"errors"
	"mime"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"ryevo/internal/guest"
	"ryevo/internal/lobby"
)

type Multiplayer struct {
	sessions        *guest.Store
	rooms           *lobby.Registry
	origins         []string
	publicOrigin    string
	alphaAccessCode string
	cookieName      string
	sockets         chan struct{}
	limits          limiter
}

type MultiplayerOptions struct {
	Origins         []string
	PublicOrigin    string
	AlphaAccessCode string
}

func NewMultiplayer(sessions *guest.Store, rooms *lobby.Registry, options MultiplayerOptions) *Multiplayer {
	name := "ryevo_session"
	socketLimit := 512
	if options.PublicOrigin != "" {
		name = "__Host-ryevo_session"
		socketLimit = 64
	}
	return &Multiplayer{sessions: sessions, rooms: rooms, origins: slices.Clone(options.Origins),
		publicOrigin: options.PublicOrigin, alphaAccessCode: options.AlphaAccessCode, cookieName: name,
		sockets: make(chan struct{}, socketLimit), limits: limiter{counts: make(map[string]window)}}
}

func (m *Multiplayer) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/guest/sessions", m.sameOrigin(m.createGuest))
	mux.HandleFunc("GET /api/v1/guest/session", m.requireGuest(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, session(r))
	}))
	mux.HandleFunc("GET /api/v1/games", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, m.rooms.Catalog()) })
	mux.HandleFunc("POST /api/v1/rooms", m.sameOrigin(m.requireGuest(m.createRoom)))
	mux.HandleFunc("POST /api/v1/rooms/join", m.sameOrigin(m.requireGuest(m.joinRoom)))
	mux.HandleFunc("GET /api/v1/rooms/{roomId}/membership", m.requireGuest(m.membership))
	mux.HandleFunc("GET /api/v1/rooms/{roomId}/invitation", m.requireGuest(m.invitation))
	mux.HandleFunc("GET /ws/v1/rooms/{roomId}", m.sameOrigin(m.requireGuest(m.socket)))
}

func (m *Multiplayer) sameOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("Origin")
		if len(values) != 1 || !slices.Contains(m.origins, values[0]) {
			writeError(w, r, http.StatusForbidden, "ORIGIN_DENIED", "This origin is unavailable to Ryevo.")
			return
		}
		next(w, r)
	}
}

type sessionKey struct{}

func session(r *http.Request) guest.Session { return r.Context().Value(sessionKey{}).(guest.Session) }

func (m *Multiplayer) findGuest(ctx context.Context, r *http.Request) (guest.Session, error) {
	cookie, err := r.Cookie(m.cookieName)
	if err != nil {
		return guest.Session{}, guest.ErrSession
	}
	return m.sessions.Recover(ctx, cookie.Value, time.Now())
}

func (m *Multiplayer) requireGuest(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Bound store lookups, including attempts with invented guest cookies.
		if m.publicOrigin != "" && !m.allow(w, r, quota{"lookup/peer/" + address(r), 360}, quota{"lookup/global", 480}) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		who, err := m.findGuest(ctx, r)
		cancel()
		if err != nil {
			multiplayerError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, who)))
	}
}

func (m *Multiplayer) createGuest(w http.ResponseWriter, r *http.Request) {
	peerLimit, globalLimit := 24, 240
	if m.publicOrigin != "" {
		peerLimit, globalLimit = 64, 96
	}
	if !m.allow(w, r, quota{"guest/ip/" + address(r), peerLimit}, quota{"guest/global", globalLimit}) {
		return
	}
	var input struct {
		DisplayName string `json:"displayName"`
		AlphaCode   string `json:"alphaCode"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	who, err := m.findGuest(ctx, r)
	if err == nil {
		writeJSON(w, http.StatusOK, who)
		return
	}
	if !errors.Is(err, guest.ErrSession) {
		multiplayerError(w, r, err)
		return
	}
	if m.alphaAccessCode != "" && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(input.AlphaCode)), []byte(m.alphaAccessCode)) != 1 {
		if m.allow(w, r, quota{"alpha/peer/" + address(r), 12}, quota{"alpha/global", 60}) {
			writeError(w, r, http.StatusForbidden, "ALPHA_ACCESS_REQUIRED", "Enter the private alpha access code.")
		}
		return
	}
	who, token, err := m.sessions.Create(ctx, input.DisplayName, time.Now())
	if err != nil {
		multiplayerError(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: m.cookieName, Value: token, Path: "/", HttpOnly: true,
		Secure: m.publicOrigin != "", SameSite: http.SameSiteLaxMode, Expires: who.ExpiresAt, MaxAge: int(guest.Lifetime.Seconds())})
	writeJSON(w, http.StatusCreated, who)
}

func (m *Multiplayer) createRoom(w http.ResponseWriter, r *http.Request) {
	who := session(r)
	if !m.allow(w, r, quota{"create/guest/" + who.ID, 6}, quota{"create/ip/" + address(r), 36}, quota{"create/global", 120}) {
		return
	}
	var input lobby.CreateOptions
	if !readJSON(w, r, &input) {
		return
	}
	admission, created, err := m.rooms.Create(r.Context(), who, r.Header.Get("Idempotency-Key"), input)
	if err != nil {
		multiplayerError(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	if admission.Invite != nil {
		admission.Invite.URL = m.publicOrigin + admission.Invite.URL
	}
	writeJSON(w, status, admission)
}

func (m *Multiplayer) joinRoom(w http.ResponseWriter, r *http.Request) {
	who := session(r)
	if !m.allow(w, r, quota{"join/guest/" + who.ID, 12}, quota{"join/ip/" + address(r), 90}, quota{"join/global", 360}) {
		return
	}
	var input lobby.JoinOptions
	if !readJSON(w, r, &input) {
		return
	}
	admission, err := m.rooms.Join(r.Context(), who, input)
	if err != nil {
		multiplayerError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, admission)
}

func (m *Multiplayer) membership(w http.ResponseWriter, r *http.Request) {
	result, err := m.rooms.Lookup(r.PathValue("roomId")).Membership(r.Context(), session(r))
	if err != nil {
		multiplayerError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (m *Multiplayer) invitation(w http.ResponseWriter, r *http.Request) {
	result, err := m.rooms.Lookup(r.PathValue("roomId")).Invitation(r.Context(), session(r))
	if err != nil {
		multiplayerError(w, r, err)
		return
	}
	result.URL = m.publicOrigin + result.URL
	writeJSON(w, http.StatusOK, result)
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	content, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || content != "application/json" {
		writeError(w, r, http.StatusUnsupportedMediaType, "INVALID_CONTENT_TYPE", "Send a JSON request.")
		return false
	}
	if err := lobby.DecodeJSON(http.MaxBytesReader(w, r.Body, lobby.MaxMessageBytes), value); err != nil {
		multiplayerError(w, r, lobby.ErrInvalid)
		return false
	}
	return true
}

func multiplayerError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, guest.ErrSession):
		err = lobby.ErrSession
	case errors.Is(err, guest.ErrLimit):
		err = &lobby.Fault{Code: "SESSION_LIMIT", Message: "Guest capacity has been reached."}
	case errors.Is(err, guest.ErrName):
		err = &lobby.Fault{Code: "INVALID_NAME", Message: guest.ErrName.Error()}
	}
	var fault *lobby.Fault
	if !errors.As(err, &fault) {
		writeError(w, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "The multiplayer service is temporarily unavailable.")
		return
	}
	status := http.StatusBadRequest
	switch fault.Code {
	case "SESSION_EXPIRED":
		status = http.StatusUnauthorized
	case "FORBIDDEN":
		status = http.StatusForbidden
	case "ROOM_UNAVAILABLE":
		status = http.StatusNotFound
	case "ROOM_FULL", "REQUEST_ID_CONFLICT":
		status = http.StatusConflict
	case "ROOM_BUSY", "ROOM_LIMIT", "SESSION_LIMIT":
		status = http.StatusServiceUnavailable
	}
	writeError(w, r, status, fault.Code, fault.Message)
}

func address(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return "unknown"
}

type quota struct {
	key   string
	limit int
}
type window struct {
	until time.Time
	hits  int
}

type limiter struct {
	mu      sync.Mutex
	counts  map[string]window
	sweepAt time.Time
}

func (l *limiter) take(now time.Time, quotas ...quota) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.sweepAt) {
		for key, entry := range l.counts {
			if !now.Before(entry.until) {
				delete(l.counts, key)
			}
		}
		l.sweepAt = now.Add(time.Minute)
	}
	for _, q := range quotas {
		entry, exists := l.counts[q.key]
		if !exists && len(l.counts) >= 4096 {
			return false
		}
		if !now.Before(entry.until) {
			entry = window{until: now.Add(time.Minute)}
		}
		entry.hits++
		l.counts[q.key] = entry
		if entry.hits > q.limit {
			return false
		}
	}
	return true
}

func (m *Multiplayer) allow(w http.ResponseWriter, r *http.Request, quotas ...quota) bool {
	if m.limits.take(time.Now(), quotas...) {
		return true
	}
	w.Header().Set("Retry-After", "60")
	writeError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Try again in a minute.")
	return false
}

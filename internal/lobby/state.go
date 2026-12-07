package lobby

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"sort"
	"time"

	"ryevo/internal/guest"
)

type MemberView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Presence string `json:"presence"`
	Ready    bool   `json:"ready"`
}

type Snapshot struct {
	ID       string       `json:"id"`
	Phase    string       `json:"phase"`
	HostID   string       `json:"hostId"`
	ViewerID string       `json:"viewerId"`
	Settings Settings     `json:"settings"`
	Members  []MemberView `json:"members"`
}

const receiptCapacity = 128

type member struct {
	guest           guest.Session
	id, role        string
	ready, attached bool
	until           time.Time
	order           uint64
	peer            *Peer
	receipts        map[string][32]byte
	ring            [receiptCapacity]string
	next            int
}

func (m *member) remember(id string, digest [32]byte) {
	if m.receipts == nil {
		m.receipts = make(map[string][32]byte)
	}
	delete(m.receipts, m.ring[m.next])
	m.ring[m.next] = id
	m.next = (m.next + 1) % receiptCapacity
	m.receipts[id] = digest
}

type state struct {
	owner               *room
	options             Options
	settings            Settings
	members             map[string]*member
	removed             map[string]bool
	host, stream        string
	revision, nextOrder uint64
	emptyUntil          time.Time
	closeCode           int
	closeReason         string
}

func (s *state) close(code int, reason string) { s.closeCode, s.closeReason = code, reason }

func (s *state) admit(who guest.Session, role string, now time.Time) *member {
	s.nextOrder++
	m := &member{guest: who, id: rand.Text(), role: role, order: s.nextOrder, until: now.Add(s.options.Grace)}
	s.members[who.ID] = m
	return m
}

func (s *state) invite() Invite {
	return Invite{Code: s.owner.code, URL: "/join#invite=" + s.owner.token}
}

func (s *state) admission(m *member, includeInvite bool) Admission {
	value := Admission{RoomID: s.owner.id, MemberID: m.id, Role: m.role, Phase: "lobby"}
	if includeInvite && s.host == m.id {
		invite := s.invite()
		value.Invite = &invite
	}
	return value
}

func (owner *room) Membership(ctx context.Context, who guest.Session) (Admission, error) {
	return call(ctx, owner, func(s *state, _ time.Time) (Admission, error) {
		m := s.members[who.ID]
		if m == nil {
			return Admission{}, ErrUnavailable
		}
		return s.admission(m, false), nil
	})
}

func (owner *room) Invitation(ctx context.Context, who guest.Session) (Invite, error) {
	return call(ctx, owner, func(s *state, _ time.Time) (Invite, error) {
		m := s.members[who.ID]
		if m == nil {
			return Invite{}, ErrUnavailable
		}
		if s.host != m.id {
			return Invite{}, ErrForbidden
		}
		return s.invite(), nil
	})
}

func (owner *room) Attach(ctx context.Context, who guest.Session, peer *Peer) error {
	_, err := call(ctx, owner, func(s *state, now time.Time) (struct{}, error) {
		m := s.members[who.ID]
		if m == nil {
			return struct{}{}, ErrUnavailable
		}
		if m.peer != nil {
			m.peer.Stop(CloseReplaced, "Connection replaced by another tab")
		}
		m.peer, m.attached, m.until = peer, true, time.Time{}
		s.publish(now)
		return struct{}{}, nil
	})
	return err
}

func (owner *room) Apply(ctx context.Context, who guest.Session, peer *Peer, cmd Command) error {
	_, err := call(ctx, owner, func(s *state, now time.Time) (struct{}, error) {
		m := s.members[who.ID]
		if m == nil || m.peer != peer || peer.stopped() {
			return struct{}{}, ErrUnavailable
		}
		if cmd.Type == "sync.request" {
			peer.Offer(s.snapshot(m, now))
			return struct{}{}, nil
		}
		body, err := json.Marshal(cmd)
		if err != nil {
			return struct{}{}, ErrInvalid
		}
		digest := sha256.Sum256(body)
		if previous, ok := m.receipts[cmd.RequestID]; ok {
			if previous != digest {
				return struct{}{}, ErrConflict
			}
			s.accept(peer, cmd.RequestID, true)
			return struct{}{}, nil
		}
		if cmd.Stream != s.stream || cmd.Revision != s.revision {
			return struct{}{}, ErrStale
		}
		if err := s.apply(m, cmd); err != nil {
			return struct{}{}, err
		}
		m.remember(cmd.RequestID, digest)
		if s.closeCode == 0 {
			s.publish(now)
		}
		s.accept(peer, cmd.RequestID, false)
		return struct{}{}, nil
	})
	return err
}

func (s *state) accept(peer *Peer, id string, duplicate bool) {
	peer.Offer(Frame{Version: 1, Type: "command.accepted", RequestID: id, Stream: s.stream, Revision: s.revision, Duplicate: duplicate})
}

func (s *state) apply(m *member, cmd Command) error {
	switch cmd.Type {
	case "room.set_ready":
		input, err := payload[struct {
			Ready *bool `json:"ready"`
		}](cmd)
		if err != nil || input.Ready == nil {
			return ErrInvalid
		}
		if m.role != Player {
			return ErrForbidden
		}
		m.ready = *input.Ready
	case "room.set_role":
		input, err := payload[struct {
			Role string `json:"role"`
		}](cmd)
		if err != nil {
			return err
		}
		return s.setRole(m, input.Role)
	case "room.set_host_mode":
		if s.host != m.id {
			return ErrForbidden
		}
		input, err := payload[struct {
			HostMode string `json:"hostMode"`
		}](cmd)
		if err != nil {
			return err
		}
		switch input.HostMode {
		case "play":
			return s.setRole(m, Player)
		case "spectate":
			return s.setRole(m, Spectator)
		default:
			return ErrInvalid
		}
	case "room.leave":
		if _, err := payload[struct{}](cmd); err != nil {
			return err
		}
		s.remove(m, "You left the room", CloseRoom)
	case "room.select_game", "room.set_settings", "room.transfer_host", "room.remove", "room.close":
		if s.host != m.id {
			return ErrForbidden
		}
		return s.hostAction(m, cmd)
	default:
		return &Fault{Code: "UNKNOWN_COMMAND", Message: "This command is unavailable in the lobby."}
	}
	return nil
}

func (s *state) hostAction(host *member, cmd Command) error {
	switch cmd.Type {
	case "room.select_game":
		input, err := payload[struct {
			GameKey string `json:"gameKey"`
		}](cmd)
		if err != nil {
			return err
		}
		settings := s.settings
		settings.GameKey = input.GameKey
		settings.PlayerLimit = min(settings.PlayerLimit, maxPlayers(input.GameKey))
		return s.setSettings(settings)
	case "room.set_settings":
		settings, err := payload[Settings](cmd)
		if err != nil {
			return err
		}
		return s.setSettings(settings)
	case "room.transfer_host", "room.remove":
		input, err := payload[struct {
			ID string `json:"targetMemberId"`
		}](cmd)
		if err != nil {
			return err
		}
		target := s.byID(input.ID)
		if target == nil || target == host {
			return ErrInvalid
		}
		if cmd.Type == "room.transfer_host" {
			if target.peer == nil || target.peer.stopped() {
				return ErrInvalid
			}
			s.host = target.id
		} else {
			if len(s.removed) >= 128 {
				return &Fault{Code: "REMOVAL_LIMIT", Message: "The room removal limit has been reached."}
			}
			s.removed[target.guest.ID] = true
			s.remove(target, "The host removed you from this room", CloseRoom)
		}
	case "room.close":
		if _, err := payload[struct{}](cmd); err != nil {
			return err
		}
		s.close(CloseRoom, "The host closed the room")
	}
	return nil
}

func (s *state) byID(id string) *member {
	for _, m := range s.members {
		if m.id == id {
			return m
		}
	}
	return nil
}

func (s *state) count(role string) int {
	count := 0
	for _, m := range s.members {
		if m.role == role {
			count++
		}
	}
	return count
}

func (s *state) full(role string) bool {
	if role == Player {
		return s.count(role) >= s.settings.PlayerLimit
	}
	return s.count(role) >= s.settings.SpectatorLimit
}

func (s *state) setRole(m *member, role string) error {
	if !validRole(role) {
		return ErrInvalid
	}
	if m.role == role {
		return nil
	}
	if s.full(role) {
		return ErrFull
	}
	m.role = role
	s.resetReady()
	return nil
}

func (s *state) setSettings(settings Settings) error {
	if !settings.valid() {
		return ErrInvalid
	}
	if s.count(Player) > settings.PlayerLimit || s.count(Spectator) > settings.SpectatorLimit {
		return &Fault{Code: "CAPACITY_CONFLICT", Message: "Move members before reducing the seat limits."}
	}
	if s.settings != settings {
		s.settings = settings
		s.resetReady()
	}
	return nil
}

func (s *state) resetReady() {
	for _, m := range s.members {
		m.ready = false
	}
}

func (s *state) remove(m *member, reason string, code int) {
	delete(s.members, m.guest.ID)
	if m.peer != nil {
		m.peer.Stop(code, reason)
	}
	if m.role == Player {
		s.resetReady()
	}
}

func (s *state) expire(now time.Time) {
	if !s.emptyUntil.IsZero() && !now.Before(s.emptyUntil) {
		s.close(CloseRoom, "This inactive room expired")
		return
	}
	changed := false
	for _, m := range s.members {
		if !now.Before(m.guest.ExpiresAt) {
			s.remove(m, "Guest session expired", CloseSession)
			changed = true
			continue
		}
		if m.peer != nil && m.peer.stopped() {
			m.peer, m.until = nil, now.Add(s.options.Grace)
			changed = true
		} else if m.peer == nil && !now.Before(m.until) {
			s.remove(m, "Room reservation expired", CloseRoom)
			changed = true
		}
	}
	if changed {
		s.publish(now)
	}
}

func (s *state) publish(now time.Time) {
	var first *member
	for _, m := range s.members {
		if m.peer != nil && !m.peer.stopped() && (first == nil || m.order < first.order) {
			first = m
		}
	}
	if s.byID(s.host) == nil {
		s.host = ""
		if first != nil {
			s.host = first.id
		}
	}
	if first != nil {
		s.emptyUntil = time.Time{}
	} else if s.emptyUntil.IsZero() {
		s.emptyUntil = now.Add(s.options.Idle)
	}
	s.revision++
	for _, m := range s.members {
		if m.peer != nil {
			m.peer.Offer(s.snapshot(m, now))
		}
	}
}

func (s *state) snapshot(viewer *member, now time.Time) Frame {
	ordered := make([]*member, 0, len(s.members))
	for _, m := range s.members {
		ordered = append(ordered, m)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].order < ordered[j].order })
	views := make([]MemberView, 0, len(ordered))
	for _, m := range ordered {
		presence := "joining"
		if m.peer != nil && !m.peer.stopped() {
			presence = "connected"
		} else if m.attached {
			presence = "reconnecting"
		}
		views = append(views, MemberView{ID: m.id, Name: m.guest.DisplayName, Role: m.role, Ready: m.ready, Presence: presence})
	}
	timestamp := now.UTC()
	return Frame{Version: 1, Type: "room.snapshot", Stream: s.stream, Revision: s.revision, Time: &timestamp,
		Room: &Snapshot{ID: s.owner.id, Phase: "lobby", HostID: s.host, ViewerID: viewer.id, Settings: s.settings, Members: views}}
}

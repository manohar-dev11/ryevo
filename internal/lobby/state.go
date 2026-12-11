package lobby

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"sort"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/guest"
)

type MemberView struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Role     string        `json:"role"`
	Presence string        `json:"presence"`
	Ready    bool          `json:"ready"`
	Computer *bot.Settings `json:"computer,omitempty"`
}

type Snapshot struct {
	ID          string       `json:"id"`
	Phase       string       `json:"phase"`
	HostID      string       `json:"hostId"`
	ViewerID    string       `json:"viewerId"`
	Settings    Settings     `json:"settings"`
	Members     []MemberView `json:"members"`
	Match       *game.View   `json:"match,omitempty"`
	CanSpectate bool         `json:"canSpectate,omitempty"`
	Practice    bool         `json:"practice,omitempty"`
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
	computer        *bot.Settings
}

func (m *member) name() string {
	if m.computer != nil {
		return m.computer.Name
	}
	return m.guest.DisplayName
}

func (m *member) livePeer() bool { return m.peer != nil && !m.peer.stopped() }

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
	progressDue         time.Time
	owner               *room
	options             Options
	settings            Settings
	match               *game.Match
	gameStarts          map[string]uint64
	members             map[string]*member
	removed             map[string]bool
	host, stream        string
	revision, nextOrder uint64
	emptyUntil          time.Time
	closeCode           int
	closeReason         string
	computerCount       int
	computerSerial      int
	computerAttempts    int
	computerWindowUntil time.Time
	computerTurns       map[string]*computerWork
	computerGeneration  uint64
}

func (s *state) close(code int, reason string) { s.closeCode, s.closeReason = code, reason }

func (s *state) practice() bool { return s.owner != nil && s.owner.created.Practice != nil }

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
	value := Admission{RoomID: s.owner.id, MemberID: m.id, Role: m.role, Phase: s.phase(), Practice: s.practice()}
	if includeInvite && s.host == m.id && !s.practice() {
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
		if s.host != m.id || s.practice() {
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
		peer.owner.Store(owner)
		if peer.stopped() {
			return struct{}{}, ErrUnavailable
		}
		if m.peer != nil && m.peer != peer {
			m.peer.Stop(CloseReplaced, "Connection replaced by another tab")
		}
		m.peer, m.attached, m.until = peer, true, time.Time{}
		if s.match != nil {
			s.match.PlayerEvent(now, m.id, game.Connected)
		}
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
			frame := s.snapshot(m, now, s.memberViews(), nil)
			frame.RequestID = cmd.RequestID
			peer.Offer(frame)
			return struct{}{}, nil
		}
		var action gameAction
		if cmd.Type == "game.act" {
			var err error
			action, err = s.authorizeGameAction(m, cmd)
			if err != nil {
				return struct{}{}, err
			}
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
		// Match actions use their current window and seat sequence. Another
		// player's simultaneous action can advance the room revision.
		if cmd.Stream != s.stream || cmd.Revision == 0 || cmd.Revision > s.revision ||
			(cmd.Type != "game.act" && cmd.Revision != s.revision) {
			return struct{}{}, ErrStale
		}
		if cmd.Type == "game.act" {
			err = s.act(m, action, now)
		} else {
			err = s.apply(m, cmd, now)
		}
		if err != nil {
			return struct{}{}, err
		}
		m.remember(cmd.RequestID, digest)
		if s.closeCode == 0 {
			if cmd.Type == "game.act" {
				s.publishProgress(now)
			} else {
				s.publish(now)
			}
		}
		s.accept(peer, cmd.RequestID, false)
		return struct{}{}, nil
	})
	return err
}

func (s *state) accept(peer *Peer, id string, duplicate bool) {
	peer.Offer(Frame{Version: 1, Type: "command.accepted", RequestID: id, Stream: s.stream, Revision: s.revision, Duplicate: duplicate})
}

func (s *state) apply(m *member, cmd Command, now time.Time) error {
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
		if s.match != nil && s.match.Phase() != game.Results {
			return ErrPhase
		}
		m.ready = *input.Ready
	case "room.set_role":
		input, err := payload[struct {
			Role string `json:"role"`
		}](cmd)
		if err != nil {
			return err
		}
		return s.setRole(m, input.Role, now)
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
			return s.setRole(m, Player, now)
		case "spectate":
			return s.setRole(m, Spectator, now)
		default:
			return ErrInvalid
		}
	case "room.leave":
		if _, err := payload[struct{}](cmd); err != nil {
			return err
		}
		s.remove(m, "You left the room", CloseRoom, now)
	case "room.select_game", "room.set_settings", "room.transfer_host", "room.remove", "room.close":
		if s.host != m.id {
			return ErrForbidden
		}
		return s.hostAction(m, cmd, now)
	case "room.add_computer", "room.update_computer", "room.remove_computer":
		if s.host != m.id {
			return ErrForbidden
		}
		return s.manageComputer(cmd, now)
	case "room.start_match", "room.end_match", "room.return_to_lobby", "room.rematch", "room.skip_round":
		if s.host != m.id {
			return ErrForbidden
		}
		return s.manageMatch(cmd, now)
	default:
		return &Fault{Code: "UNKNOWN_COMMAND", Message: "This room command is unavailable."}
	}
	return nil
}

func (s *state) hostAction(host *member, cmd Command, now time.Time) error {
	switch cmd.Type {
	case "room.select_game":
		if s.match != nil {
			return ErrPhase
		}
		input, err := payload[struct {
			GameKey string `json:"gameKey"`
		}](cmd)
		if err != nil {
			return err
		}
		settings := s.settings
		settings.GameKey = input.GameKey
		definition := s.options.definition(input.GameKey)
		settings.PlayerLimit = min(max(settings.PlayerLimit, definition.MinPlayers), definition.MaxPlayers)
		settings.SpectatorLimit = min(settings.SpectatorLimit, roomCapacity-settings.PlayerLimit)
		if settings.GameKey != s.settings.GameKey {
			settings.GameOptions = nil
			watchers := s.count(Spectator) + max(0, s.count(Player)-settings.PlayerLimit)
			settings.SpectatorLimit = max(settings.SpectatorLimit, watchers)
		}
		return s.setSettings(settings, nil)
	case "room.set_settings":
		if s.match != nil {
			return ErrPhase
		}
		setup, err := payload[struct {
			Settings
			PlayerIDs *[]string `json:"playerIds"`
		}](cmd)
		if err != nil {
			return err
		}
		return s.setSettings(setup.Settings, setup.PlayerIDs)
	case "room.transfer_host", "room.remove":
		input, err := payload[struct {
			ID string `json:"targetMemberId"`
		}](cmd)
		if err != nil {
			return err
		}
		target := s.byID(input.ID)
		if target == nil || target == host || target.computer != nil {
			return ErrInvalid
		}
		if cmd.Type == "room.transfer_host" {
			if s.match != nil {
				return ErrPhase
			}
			if target.peer == nil || target.peer.stopped() {
				return ErrInvalid
			}
			s.host = target.id
		} else {
			if len(s.removed) >= 128 {
				return &Fault{Code: "REMOVAL_LIMIT", Message: "The room removal limit has been reached."}
			}
			s.removed[target.guest.ID] = true
			s.remove(target, "The host removed you from this room", CloseRoom, now)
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

func (s *state) setRole(m *member, role string, now time.Time) error {
	if !validRole(role) {
		return ErrInvalid
	}
	if m.role == role {
		return nil
	}
	if s.practice() || m.computer != nil {
		return ErrPractice
	}
	if s.match != nil && (m.id == s.host || role != Spectator || !s.match.AllowsActiveSpectating()) {
		return ErrPhase
	}
	if s.full(role) {
		return ErrFull
	}
	m.role = role
	if s.match != nil {
		s.match.PlayerEvent(now, m.id, game.Departed)
	}
	s.resetReady()
	return nil
}

func (s *state) setSettings(settings Settings, playerIDs *[]string) error {
	switching := settings.GameKey != s.settings.GameKey
	if s.practice() && (switching || settings.PlayerLimit != s.settings.PlayerLimit || settings.SpectatorLimit != s.settings.SpectatorLimit) {
		return ErrPractice
	}
	if !switching && len(settings.GameOptions) == 0 {
		settings.GameOptions = s.settings.GameOptions
	}
	settings, err := s.options.configure(settings)
	if err != nil {
		return err
	}
	players, err := s.lobbyPlayers(settings, playerIDs, switching)
	if err != nil {
		return err
	}
	rosterChanged := false
	for _, m := range s.members {
		role := Spectator
		if players[m.id] {
			role = Player
		}
		if m.role != role {
			m.role = role
			rosterChanged = true
		}
	}
	if rosterChanged || switching || s.settings.PlayerLimit != settings.PlayerLimit || s.settings.SpectatorLimit != settings.SpectatorLimit ||
		!bytes.Equal(s.settings.GameOptions, settings.GameOptions) {
		s.settings = settings
		s.resetReady()
	}
	return nil
}

// Resolve a complete roster before changing any membership. The host's room
// mode is independent and can be changed through room.set_host_mode.
func (s *state) lobbyPlayers(settings Settings, requested *[]string, switching bool) (map[string]bool, error) {
	players := make(map[string]bool, settings.PlayerLimit)
	hostPlays := s.byID(s.host).role == Player
	if requested != nil {
		if len(*requested) > settings.PlayerLimit {
			return nil, ErrFull
		}
		for _, id := range *requested {
			if players[id] || s.byID(id) == nil {
				return nil, ErrInvalid
			}
			players[id] = true
		}
		if players[s.host] != hostPlays {
			return nil, ErrForbidden
		}
	} else {
		if hostPlays {
			players[s.host] = true
		}
		for _, m := range s.members {
			if m.computer != nil {
				players[m.id] = true
			}
		}
		for _, m := range s.orderedMembers() {
			if m.role == Player && (!switching || len(players) < settings.PlayerLimit) {
				players[m.id] = true
			}
		}
	}
	for _, m := range s.members {
		if m.computer == nil {
			continue
		}
		if settings.GameKey != "" && !s.options.Games.Lookup(settings.GameKey).SupportsComputer(m.computer.Difficulty) {
			return nil, ErrComputersUnavailable
		}
		if !players[m.id] {
			return nil, ErrComputerRoster
		}
	}
	if len(players) > settings.PlayerLimit || len(s.members)-len(players) > settings.SpectatorLimit {
		return nil, &Fault{Code: "CAPACITY_CONFLICT", Message: "Choose a roster that fits both seat limits."}
	}
	return players, nil
}

func (s *state) resetReady() {
	for _, m := range s.members {
		m.ready = m.computer != nil
	}
}

func (s *state) remove(m *member, reason string, code int, now time.Time) {
	if m.computer == nil {
		delete(s.members, m.guest.ID)
	} else {
		delete(s.members, computerKey(m.id))
		s.computerCount--
	}
	if m.peer != nil {
		m.peer.Stop(code, reason)
	}
	if m.role == Player {
		s.resetReady()
		if s.match != nil {
			s.match.PlayerEvent(now, m.id, game.Departed)
		}
	}
	if s.computerCount != 0 && s.computerCount == len(s.members) {
		s.close(CloseRoom, "The last human guest left the room")
	}
}

// A nil member represents a room or match deadline. Room expiry wins ties,
// followed by the match deadline and then memberships in join order.
func (s *state) nextExpiry() (time.Time, *member) {
	when := s.emptyUntil
	if s.match != nil {
		target := s.match.Deadline()
		if !target.IsZero() && (when.IsZero() || target.Before(when)) {
			when = target
		}
	}
	var due *member
	for _, m := range s.members {
		if m.computer != nil {
			continue
		}
		target := m.guest.ExpiresAt
		if m.peer == nil && m.until.Before(target) {
			target = m.until
		}
		if when.IsZero() || target.Before(when) || (target.Equal(when) && due != nil && m.order < due.order) {
			when, due = target, m
		}
	}
	return when, due
}

func (s *state) expire(now time.Time) {
	changed := false
	for when, due := s.nextExpiry(); !when.IsZero() && !now.Before(when); when, due = s.nextExpiry() {
		switch {
		case due != nil && when.Equal(due.guest.ExpiresAt):
			s.remove(due, "Guest session expired", CloseSession, now)
		case due != nil:
			s.remove(due, "Room reservation expired", CloseRoom, now)
		case when.Equal(s.emptyUntil):
			s.close(CloseRoom, "This inactive room expired")
			return
		default:
			s.match.Tick(now)
		}
		if s.closeCode != 0 {
			return
		}
		changed = true
	}
	var disconnected []*member
	for _, m := range s.members {
		if m.peer != nil && m.peer.stopped() {
			disconnected = append(disconnected, m)
		}
	}
	sort.Slice(disconnected, func(i, j int) bool { return disconnected[i].order < disconnected[j].order })
	for _, m := range disconnected {
		m.peer, m.until = nil, now.Add(s.options.Grace)
		if s.match != nil {
			s.match.PlayerEvent(now, m.id, game.Disconnected)
		}
	}
	if changed || len(disconnected) != 0 || !s.progressDue.IsZero() && !now.Before(s.progressDue) {
		s.publish(now)
	}
}

func (s *state) publishProgress(now time.Time) {
	if delay := s.match.ProgressInterval(); delay > 0 {
		if s.progressDue.IsZero() {
			s.progressDue = now.Add(delay)
		}
		return
	}
	s.publish(now)
}
func (s *state) publish(now time.Time) {
	s.progressDue = time.Time{}
	var first *member
	for _, m := range s.members {
		if m.livePeer() && (first == nil || m.order < first.order) {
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
	views := s.memberViews()
	var publicMatch *game.View
	for _, m := range s.members {
		if !m.livePeer() {
			continue
		}
		var projection *game.View
		if s.match != nil && !s.match.HasSeat(m.id) {
			if publicMatch == nil {
				// A nil player produces the public projection. It is immutable for
				// this revision and can be shared by all viewers without eligible seats.
				view := s.match.View(now, "")
				publicMatch = &view
			}
			projection = publicMatch
		}
		m.peer.Offer(s.snapshot(m, now, views, projection))
	}
}

func (s *state) orderedMembers() []*member {
	ordered := make([]*member, 0, len(s.members))
	for _, m := range s.members {
		ordered = append(ordered, m)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].order < ordered[j].order })
	return ordered
}

func (s *state) memberViews() []MemberView {
	ordered := s.orderedMembers()
	views := make([]MemberView, 0, len(ordered))
	for _, m := range ordered {
		presence := "joining"
		if m.computer != nil || m.livePeer() {
			presence = "connected"
		} else if m.attached {
			presence = "reconnecting"
		}
		views = append(views, MemberView{ID: m.id, Name: m.name(), Role: m.role, Ready: m.ready, Presence: presence, Computer: m.computer})
	}
	return views
}

func (s *state) snapshot(viewer *member, now time.Time, members []MemberView, publicMatch *game.View) Frame {
	room := &Snapshot{ID: s.owner.id, Phase: s.phase(), HostID: s.host, ViewerID: viewer.id, Settings: s.settings, Members: members, Practice: s.practice()}
	if s.match != nil {
		room.Match = publicMatch
		if room.Match == nil {
			match := s.match.View(now, viewer.id)
			room.Match = &match
		}
		room.CanSpectate = viewer.role == Player && viewer.id != s.host &&
			s.match.AllowsActiveSpectating() && !s.full(Spectator)
	}
	timestamp := now.UTC()
	return Frame{Version: 1, Type: "room.snapshot", Stream: s.stream, Revision: s.revision, Time: &timestamp,
		Room: room}
}

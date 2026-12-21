package game

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"slices"
	"time"
)

type Phase string

const (
	Starting Phase = "starting"
	Active   Phase = "active"
	Results  Phase = "results"
)

type MatchSetup struct {
	ID, RoomID string
	Now        time.Time
	Countdown  time.Duration
	Settings   json.RawMessage
	Players    []Participant
	Rematch    bool
	Practice   bool
	GameIndex  uint64
}

type TimerView struct {
	Kind     TimerKind `json:"kind"`
	Deadline time.Time `json:"deadline"`
}

type View struct {
	ID                 string          `json:"id"`
	GameKey            string          `json:"gameKey"`
	Sequence           uint64          `json:"sequence"`
	WindowID           uint64          `json:"windowId"`
	ViewVersion        int             `json:"viewVersion"`
	NextActionSequence uint64          `json:"nextActionSequence,omitempty"`
	Players            []Participant   `json:"players"`
	Timer              *TimerView      `json:"timer,omitempty"`
	EndsBy             *time.Time      `json:"endsBy,omitempty"`
	Projection         json.RawMessage `json:"projection,omitempty"`
	Result             *Result         `json:"result,omitempty"`
}

// Match is a sequential state machine. Its room owns calls and timer delivery.
type Match struct {
	id, roomID         string
	game               *Registration
	settings           json.RawMessage
	state              running
	phase              Phase
	startedAt, endsBy  time.Time
	sequence, windowID uint64
	window             Window
	players            []Participant
	nextAction         []uint64
	result             *Result
	rematch, practice  bool
	seed               uint64
	gameIndex          uint64
}

func NewMatch(game *Registration, setup MatchSetup) (*Match, error) {
	if !game.Playable() || setup.ID == "" || setup.RoomID == "" || setup.Countdown < 0 ||
		len(setup.Players) < game.definition.MinPlayers || len(setup.Players) > game.definition.MaxPlayers {
		return nil, ErrInput
	}
	settings, err := game.Settings(setup.Settings)
	if err != nil {
		return nil, err
	}
	next := make([]uint64, len(setup.Players))
	seen := make(map[string]bool, len(setup.Players))
	for i, player := range setup.Players {
		if player.MemberID == "" || !player.Connected || player.Forfeited || seen[player.MemberID] {
			return nil, ErrInput
		}
		if player.Computer && len(game.definition.ComputerDifficulties) == 0 {
			return nil, ErrInput
		}
		seen[player.MemberID] = true
		next[i] = 1
	}
	now := setup.Now.UTC()
	return &Match{
		id: setup.ID, roomID: setup.RoomID, game: game, settings: settings,
		players: slices.Clone(setup.Players), nextAction: next, rematch: setup.Rematch, practice: setup.Practice, gameIndex: setup.GameIndex,
		startedAt: now, phase: Starting, sequence: 1,
		window: Window{Kind: Countdown, Deadline: now.Add(setup.Countdown)},
	}, nil
}

func (m *Match) ID() string   { return m.id }
func (m *Match) Phase() Phase { return m.phase }

func (m *Match) AllowsActiveSpectating() bool {
	return m.phase == Active && m.game.definition.AllowActiveSpectating
}

func (m *Match) playerIndex(id string) int {
	return slices.IndexFunc(m.players, func(p Participant) bool { return p.MemberID == id })
}

func (m *Match) HasSeat(id string) bool {
	index := m.playerIndex(id)
	return index >= 0 && !m.players[index].Forfeited
}

func (m *Match) context(now time.Time) Context {
	return Context{Now: now.UTC(), WindowID: m.windowID, Players: slices.Clone(m.players)}
}

func (m *Match) Deadline() time.Time {
	if !m.endsBy.IsZero() && (m.window.Deadline.IsZero() || !m.endsBy.After(m.window.Deadline)) {
		return m.endsBy
	}
	return m.window.Deadline
}

// Tick handles the next deadline only when due. A newly scheduled window is
// relative to the time handed to the rules at this transition.
func (m *Match) Tick(now time.Time) {
	deadline := m.Deadline()
	if deadline.IsZero() || now.Before(deadline) {
		return
	}
	if m.phase == Starting {
		m.begin(now)
		return
	}
	kind := m.window.Kind
	if deadline.Equal(m.endsBy) {
		kind = MatchLimit
	}
	step := m.state.event(m.context(now), Event{Kind: Timeout, Timer: kind})
	switch {
	case kind == MatchLimit && step.finish == nil:
		m.finish(now, Finish{Abandoned, LimitReached})
	case step.finish == nil && step.window == nil:
		m.finish(now, Finish{Abandoned, EngineError})
	default:
		m.advance(now, step)
	}
}

func (m *Match) begin(now time.Time) {
	m.windowID++
	var seed [16]byte
	_, _ = rand.Read(seed[:])
	m.seed = binary.LittleEndian.Uint64(seed[8:])
	state, opening, duration, err := m.game.start(Setup{
		Context: m.context(now), Seed: binary.LittleEndian.Uint64(seed[:8]), Rematch: m.rematch, GameIndex: m.gameIndex,
	}, m.settings)
	m.settings = nil
	m.state = state
	if err != nil || !validWindow(opening, now) || duration < 0 {
		m.finish(now, Finish{Abandoned, EngineError})
		return
	}
	m.phase, m.window = Active, opening
	m.sequence++
	if duration > 0 {
		m.endsBy = now.UTC().Add(duration)
	}
}

func validWindow(window Window, now time.Time) bool {
	return (window.Kind == Turn || window.Kind == Round || window.Kind == Reveal || window.Kind == Intermission) &&
		(window.Deadline.IsZero() || window.Deadline.After(now))
}

func (m *Match) Act(now time.Time, memberID string, windowID, sequence uint64, raw json.RawMessage) error {
	if m.phase != Active || !m.window.Actions {
		return ErrPhase
	}
	slot := m.playerIndex(memberID)
	if slot < 0 || !m.players[slot].Connected || m.players[slot].Forfeited {
		return ErrSeat
	}
	deadline := m.Deadline()
	if windowID != m.windowID || sequence != m.nextAction[slot] || (!deadline.IsZero() && !now.Before(deadline)) {
		return ErrStale
	}
	step, err := m.state.act(m.context(now), m.players[slot], raw)
	if err != nil {
		return err
	}
	m.nextAction[slot]++
	m.advance(now, step)
	return nil
}

func (m *Match) PlayerEvent(now time.Time, id string, kind EventKind) {
	slot := m.playerIndex(id)
	if m.phase == Results || slot < 0 || m.players[slot].Forfeited {
		return
	}
	p := &m.players[slot]
	switch kind {
	case Connected, Disconnected:
		connected := kind == Connected
		if p.Connected == connected {
			return
		}
		p.Connected = connected
	case Departed:
		p.Connected, p.Forfeited = false, true
		if m.phase == Starting {
			m.finish(now, Finish{Abandoned, RosterChanged})
			return
		}
		if !slices.ContainsFunc(m.players, func(p Participant) bool { return !p.Forfeited }) {
			m.finish(now, Finish{Abandoned, AllPlayersLeft})
			return
		}
	default:
		return
	}
	if m.state != nil {
		m.advance(now, m.state.event(m.context(now), Event{Kind: kind, Player: *p}))
	} else {
		m.sequence++
	}
}

func (m *Match) advance(now time.Time, step transition) {
	if step.finish != nil {
		m.finish(now, *step.finish)
		return
	}
	if step.window != nil {
		if !validWindow(*step.window, now) {
			m.finish(now, Finish{Abandoned, EngineError})
			return
		}
		m.window = *step.window
		m.windowID++
	}
	m.sequence++
}

func (m *Match) ProgressInterval() time.Duration {
	if m.phase != Active {
		return 0
	}
	return m.game.definition.ProgressInterval
}
func (m *Match) MinimumComputerDelay() time.Duration { return m.game.definition.MinimumComputerDelay }
func (m *Match) SkipRound(now time.Time) error {
	if m.phase != Active || m.window.Kind != Round || !m.game.definition.AllowHostRoundSkip {
		return ErrPhase
	}
	if deadline := m.Deadline(); !deadline.IsZero() && !now.Before(deadline) {
		return ErrStale
	}
	m.advance(now, m.state.event(m.context(now), Event{Kind: HostSkipped}))
	return nil
}

func (m *Match) Cancel(now time.Time) {
	m.finish(now, Finish{Abandoned, HostCancelled})
}

func (m *Match) Close() {
	if m.state != nil {
		m.state.cleanup()
		m.state = nil
	}
	m.window, m.endsBy, m.settings = Window{}, time.Time{}, nil
}

func (m *Match) finish(now time.Time, end Finish) {
	if m.result != nil {
		return
	}
	m.result = m.buildResult(now.UTC(), end)
	m.phase = Results
	m.sequence++
	m.Close()
}

func (m *Match) View(now time.Time, memberID string) View {
	view := View{
		ID: m.id, GameKey: m.game.definition.Key, Sequence: m.sequence, WindowID: m.windowID,
		ViewVersion: m.game.definition.ViewVersion, Players: slices.Clone(m.players), Result: m.result,
	}
	if !m.window.Deadline.IsZero() {
		view.Timer = &TimerView{Kind: m.window.Kind, Deadline: m.window.Deadline.UTC()}
	}
	if !m.endsBy.IsZero() {
		end := m.endsBy.UTC()
		view.EndsBy = &end
	}
	if m.state != nil {
		var player *Participant
		if slot := m.playerIndex(memberID); slot >= 0 && !m.players[slot].Forfeited {
			player = &m.players[slot]
			if m.window.Actions && player.Connected {
				view.NextActionSequence = m.nextAction[slot]
			}
		}
		view.Projection, _ = m.state.view(m.context(now), player)
		if view.Projection == nil {
			view.NextActionSequence = 0
		}
	}
	return view
}

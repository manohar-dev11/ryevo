package lobby

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"ryevo/internal/game"
)

type gameAction struct {
	MatchID        string          `json:"matchId"`
	WindowID       uint64          `json:"windowId"`
	ActionSequence uint64          `json:"actionSequence"`
	Action         json.RawMessage `json:"action"`
}

func (s *state) phase() string {
	if s.match == nil {
		return "lobby"
	}
	return string(s.match.Phase())
}

func (s *state) authorizeGameAction(m *member, cmd Command) (gameAction, error) {
	input, err := payload[gameAction](cmd)
	if err != nil || input.MatchID == "" || input.WindowID == 0 || input.ActionSequence == 0 ||
		len(input.Action) == 0 || len(input.Action) > game.MaxActionBytes {
		return gameAction{}, ErrInvalid
	}
	if s.match == nil || s.match.ID() != input.MatchID {
		return gameAction{}, ErrMatch
	}
	if m.role != Player || m.computer != nil || !s.match.HasSeat(m.id) {
		return gameAction{}, ErrForbidden
	}
	return input, nil
}

func (s *state) act(m *member, input gameAction, now time.Time) error {
	err := s.match.Act(now, m.id, input.WindowID, input.ActionSequence, input.Action)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, game.ErrPhase):
		return ErrPhase
	case errors.Is(err, game.ErrStale):
		return ErrStaleAction
	case errors.Is(err, game.ErrInput):
		return ErrInvalid
	case errors.Is(err, game.ErrSeat):
		return ErrForbidden
	default:
		return ErrAction
	}
}

func (s *state) manageMatch(cmd Command, now time.Time) error {
	if cmd.Type == "room.start_match" {
		if _, err := payload[struct{}](cmd); err != nil {
			return err
		}
		if s.match != nil {
			return ErrPhase
		}
		return s.start(now, false)
	}
	input, err := payload[struct {
		MatchID  string `json:"matchId"`
		WindowID uint64 `json:"windowId,omitempty"`
	}](cmd)
	if err != nil || input.MatchID == "" {
		return ErrInvalid
	}
	if s.match == nil || s.match.ID() != input.MatchID {
		return ErrMatch
	}
	phase := s.match.Phase()
	switch cmd.Type {
	case "room.skip_round":
		if s.match.View(now, "").WindowID != input.WindowID {
			return ErrStaleAction
		}
		if s.match.SkipRound(now) != nil {
			return ErrPhase
		}
	case "room.end_match":
		if phase == game.Results {
			return ErrPhase
		}
		s.match.Cancel(now)
	case "room.return_to_lobby":
		if phase != game.Results {
			return ErrPhase
		}
		s.match = nil
		s.resetReady()
	case "room.rematch":
		if phase != game.Results {
			return ErrPhase
		}
		return s.start(now, true)
	}
	return nil
}

func (s *state) start(now time.Time, rematch bool) error {
	module := s.options.Games.Lookup(s.settings.GameKey)
	if !module.Playable() {
		return ErrNoGame
	}
	d := module.Definition()
	players := make([]game.Participant, 0, s.settings.PlayerLimit)
	for _, m := range s.orderedMembers() {
		if m.role != Player {
			continue
		}
		if (!m.ready && !(s.practice() && m.id == s.host)) || (m.computer == nil && !m.livePeer()) {
			return ErrRoster
		}
		if m.computer != nil && !module.SupportsComputer(m.computer.Difficulty) {
			return ErrComputersUnavailable
		}
		players = append(players, game.Participant{MemberID: m.id, Name: m.name(), Connected: true, Computer: m.computer != nil})
	}
	if len(players) < d.MinPlayers || len(players) > min(s.settings.PlayerLimit, d.MaxPlayers) ||
		len(slices.DeleteFunc(slices.Clone(players), func(p game.Participant) bool { return p.Computer })) < d.MinHumanPlayers {
		return ErrRoster
	}
	gameKey := s.settings.GameKey
	index := s.gameStarts[gameKey]
	match, err := game.NewMatch(module, game.MatchSetup{
		ID: rand.Text(), RoomID: s.owner.id, Now: now, Countdown: s.options.Countdown,
		Settings: s.settings.GameOptions, Players: players, Rematch: rematch, Practice: s.practice(), GameIndex: index,
	})
	if err != nil {
		return ErrInvalid
	}
	s.match = match
	if s.gameStarts == nil {
		s.gameStarts = make(map[string]uint64)
	}
	s.gameStarts[gameKey] = index + 1
	s.resetReady()
	return nil
}

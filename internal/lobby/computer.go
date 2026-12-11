package lobby

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/guest"
)

const computerAddsPerMinute = 12

var (
	ErrComputersUnavailable = &Fault{Code: "COMPUTERS_UNAVAILABLE", Message: "This game does not support that computer difficulty."}
	ErrComputerRoster       = &Fault{Code: "COMPUTER_ROSTER", Message: "Remove the computer player before changing its seat or choosing an unsupported game."}
	ErrComputerLimit        = &Fault{Code: "COMPUTER_LIMIT", Message: "This room has added too many computer players. Try again in a minute.", Retryable: true}
	ErrPractice             = &Fault{Code: "PRACTICE_ROOM", Message: "Practice is private and keeps its original game and seats."}
)

func (o Options) computerSettings(gameKey string, settings bot.Settings) (bot.Settings, error) {
	if module := o.Games.Lookup(gameKey); module != nil && !module.Playable() {
		return bot.Settings{}, ErrNoGame
	}
	if !settings.Difficulty.Valid() {
		return bot.Settings{}, ErrInvalid
	}
	if gameKey == "" {
		if !slices.ContainsFunc(o.Games.Definitions(), func(d game.Definition) bool {
			return slices.Contains(d.ComputerDifficulties, settings.Difficulty)
		}) {
			return bot.Settings{}, ErrComputersUnavailable
		}
	} else if !o.Games.Lookup(gameKey).SupportsComputer(settings.Difficulty) {
		return bot.Settings{}, ErrComputersUnavailable
	}
	if settings.DelayMS == 0 {
		settings.DelayMS = bot.DefaultDelayMS
	}
	if settings.DelayMS < bot.MinDelayMS || settings.DelayMS > bot.MaxDelayMS {
		return bot.Settings{}, ErrInvalid
	}
	settings.Name = strings.TrimSpace(settings.Name)
	if settings.Name != "" {
		name, err := guest.NormalizeName(settings.Name)
		if err != nil {
			return bot.Settings{}, ErrInvalid
		}
		settings.Name = name
	}
	return settings, nil
}

func computerKey(id string) string { return "computer:" + id }

func (s *state) admitComputer(settings bot.Settings) {
	s.nextOrder++
	s.computerSerial++
	if settings.Name == "" {
		settings.Name = fmt.Sprintf("Computer %d", s.computerSerial)
	}
	id := rand.Text()
	s.members[computerKey(id)] = &member{id: id, role: Player, ready: true, order: s.nextOrder, computer: &settings}
	s.computerCount++
}

func (s *state) manageComputer(cmd Command, now time.Time) error {
	if s.match != nil {
		return ErrPhase
	}
	if s.practice() && cmd.Type != "room.update_computer" {
		return ErrPractice
	}
	switch cmd.Type {
	case "room.add_computer":
		input, err := payload[bot.Settings](cmd)
		if err != nil {
			return err
		}
		settings, err := s.options.computerSettings(s.settings.GameKey, input)
		if err != nil {
			return err
		}
		if s.full(Player) {
			return ErrFull
		}
		if !now.Before(s.computerWindowUntil) {
			s.computerAttempts = 0
			s.computerWindowUntil = now.Add(time.Minute)
		}
		if s.computerAttempts >= computerAddsPerMinute {
			return ErrComputerLimit
		}
		s.computerAttempts++
		s.admitComputer(settings)
		s.resetReady()
	case "room.update_computer":
		input, err := payload[struct {
			Target string `json:"targetMemberId"`
			bot.Settings
		}](cmd)
		if err != nil {
			return err
		}
		target := s.members[computerKey(input.Target)]
		if target == nil {
			return ErrInvalid
		}
		settings, err := s.options.computerSettings(s.settings.GameKey, input.Settings)
		if err != nil {
			return err
		}
		if settings.Name == "" {
			settings.Name = target.computer.Name
		}
		if settings != *target.computer {
			target.computer = &settings
			s.resetReady()
		}
	case "room.remove_computer":
		input, err := payload[struct {
			Target string `json:"targetMemberId"`
		}](cmd)
		if err != nil {
			return err
		}
		target := s.members[computerKey(input.Target)]
		if target == nil {
			return ErrInvalid
		}
		s.remove(target, "", CloseRoom, now)
	}
	return nil
}

type computerWork struct {
	turn       game.ComputerTurn
	generation uint64
	at         time.Time
	plan       bot.Plan
	cancel     context.CancelFunc
}

type computerDecision struct {
	memberID   string
	generation uint64
	action     json.RawMessage
}

func (s *state) hasLiveHuman(now time.Time) bool {
	for _, m := range s.members {
		if m.livePeer() && now.Before(m.guest.ExpiresAt) {
			return true
		}
	}
	return false
}

func (w *computerWork) finish() {
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
	w.at, w.plan = time.Time{}, bot.Plan{}
}

func (s *state) cancelComputers() {
	for _, work := range s.computerTurns {
		work.finish()
	}
	clear(s.computerTurns)
}

func (s *state) nextComputerWake() time.Time {
	var next time.Time
	for _, work := range s.computerTurns {
		if !work.at.IsZero() && (next.IsZero() || work.at.Before(next)) {
			next = work.at
		}
	}
	return next
}

// updateComputers runs only in the room owner. Workers receive only the plan,
// and can send a single decision back to the owner's bounded inbox.
func (s *state) updateComputers(ctx context.Context, pool *bot.Pool, now time.Time) bool {
	if s.computerCount == 0 || s.match == nil || s.match.Phase() != game.Active || !s.hasLiveHuman(now) {
		s.cancelComputers()
		return false
	}
	if s.computerTurns == nil {
		s.computerTurns = make(map[string]*computerWork)
	}
	for id, work := range s.computerTurns {
		turn, ok := s.match.ComputerTurn(id)
		if !ok || turn != work.turn || s.members[computerKey(id)] == nil {
			work.finish()
			delete(s.computerTurns, id)
		}
	}
	changed := false
	for _, m := range s.orderedMembers() {
		if m.computer == nil {
			continue
		}
		turn, ok := s.match.ComputerTurn(m.id)
		if !ok {
			continue
		}
		work := s.computerTurns[m.id]
		if work == nil {
			s.computerGeneration++
			work = &computerWork{turn: turn, generation: s.computerGeneration}
			s.computerTurns[m.id] = work
			if plan, ok := s.match.PrepareComputer(now, m.id, m.computer.Difficulty); ok {
				delay := min(bot.MaxDelayMS, m.computer.DelayMS+min(plan.JitterMS, m.computer.DelayMS/4))
				work.at, work.plan = now.Add(max(time.Duration(delay)*time.Millisecond, s.match.MinimumComputerDelay())), plan
				if !turn.Deadline.IsZero() {
					work.at = earliest(work.at, turn.Deadline.Add(-plan.Time-time.Millisecond))
				}
			}
		}
		if work.at.IsZero() || now.Before(work.at) {
			continue
		}
		if work.cancel == nil && s.submitComputer(ctx, pool, m.id, work, now) {
			continue
		}
		// An expired computation or a full queue uses the first legal action
		// captured when the turn opened. A late action is still rejected.
		changed = s.applyComputer(computerDecision{m.id, work.generation, work.plan.Fallback}, now) || changed
	}
	return changed
}

func (s *state) submitComputer(parent context.Context, pool *bot.Pool, id string, work *computerWork, now time.Time) bool {
	limit := work.plan.Time
	if !work.turn.Deadline.IsZero() {
		limit = min(limit, work.turn.Deadline.Sub(now))
	}
	ctx, cancel := context.WithTimeout(parent, limit)
	inbox, generation := s.owner.decisions, work.generation
	if !pool.TrySubmit(ctx, work.plan, func(action json.RawMessage) {
		select {
		case inbox <- computerDecision{id, generation, action}:
		default:
		}
	}) {
		cancel()
		return false
	}
	work.at, work.cancel = now.Add(limit), cancel
	return true
}

func (s *state) applyComputer(decision computerDecision, now time.Time) bool {
	work := s.computerTurns[decision.memberID]
	if work == nil || work.generation != decision.generation || work.at.IsZero() {
		return false
	}
	fallback := work.plan.Fallback
	work.finish()
	m := s.members[computerKey(decision.memberID)]
	if s.match == nil || m == nil || m.role != Player || !s.hasLiveHuman(now) {
		return false
	}
	turn, ok := s.match.ComputerTurn(m.id)
	if !ok || turn != work.turn || (!turn.Deadline.IsZero() && !now.Before(turn.Deadline)) {
		return false
	}
	action := gameAction{turn.MatchID, turn.WindowID, turn.Sequence, decision.action}
	if s.act(m, action, now) == nil {
		return true
	}
	if !bytes.Equal(fallback, decision.action) {
		action.Action = fallback
		return s.act(m, action, now) == nil
	}
	return false
}

func earliest(a, b time.Time) time.Time {
	if a.IsZero() || (!b.IsZero() && b.Before(a)) {
		return b
	}
	return a
}

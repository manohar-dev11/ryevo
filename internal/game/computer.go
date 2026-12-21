package game

import (
	"encoding/json"
	"slices"
	"time"

	"ryevo/internal/bot"
)

// ComputerAdapter projects only information a computer seat may use. Project
// runs in the owner, must be cheap, and must return a copy that shares no
// mutable data with the match. LegalActions also runs in the owner.
type ComputerAdapter[C, S, A, V any] struct {
	Project  func(Context, C, S, Participant, bot.Difficulty, uint64) (V, bool)
	Strategy bot.Strategy[V, A]
}

type computerPlanner[S any] func(Context, S, Participant, bot.Difficulty, uint64) (bot.Plan, bool)

// RegisterWithComputer explicitly pairs the normal game rules with a typed
// adapter. The action type must be the same type the game already validates.
func RegisterWithComputer[C, S, A, P, V, I any](module Module[C, S, A, P, V], adapter ComputerAdapter[C, S, A, I]) Registration {
	return register(module, adapter.Strategy.Difficulties(), func(config C) computerPlanner[S] {
		return func(ctx Context, state S, player Participant, level bot.Difficulty, seed uint64) (bot.Plan, bool) {
			view, ok := adapter.Project(ctx, config, state, player, level, seed)
			if !ok {
				return bot.Plan{}, false
			}
			return bot.Prepare(adapter.Strategy, view, level, seed, func(action A) (json.RawMessage, error) {
				return encodeObject(action, MaxActionBytes)
			})
		}
	})
}

func (r *Registration) SupportsComputer(level bot.Difficulty) bool {
	return r.Playable() && slices.Contains(r.definition.ComputerDifficulties, level)
}

func (i *instance[C, S, A, P, V]) prepareComputer(ctx Context, player Participant, level bot.Difficulty, seed uint64) (bot.Plan, bool) {
	if i.computer == nil {
		return bot.Plan{}, false
	}
	return i.computer(ctx, i.state, player, level, seed)
}

// ComputerTurn is the action version of an individual seat. An unrelated
// room revision or a simultaneous action by another seat does not invalidate it.
type ComputerTurn struct {
	MatchID  string
	WindowID uint64
	Sequence uint64
	Deadline time.Time
}

func (m *Match) ComputerTurn(memberID string) (ComputerTurn, bool) {
	if m.phase != Active || !m.window.Actions {
		return ComputerTurn{}, false
	}
	slot := m.playerIndex(memberID)
	if slot < 0 || !m.players[slot].Computer || !m.players[slot].Connected || m.players[slot].Forfeited {
		return ComputerTurn{}, false
	}
	return ComputerTurn{m.id, m.windowID, m.nextAction[slot], m.Deadline()}, true
}

func (m *Match) PrepareComputer(now time.Time, memberID string, level bot.Difficulty) (bot.Plan, bool) {
	turn, ok := m.ComputerTurn(memberID)
	if !ok || !m.game.SupportsComputer(level) || (!turn.Deadline.IsZero() && !now.Before(turn.Deadline)) {
		return bot.Plan{}, false
	}
	slot := m.playerIndex(memberID)
	seed := m.seed ^ (turn.WindowID * 0x9e3779b97f4a7c15) ^ (uint64(slot+1) * 0xbf58476d1ce4e5b9) ^ turn.Sequence
	return m.state.prepareComputer(m.context(now), m.players[slot], level, seed)
}

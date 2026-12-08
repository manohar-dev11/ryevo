// Package bot schedules bounded work on immutable computer-player inputs.
package bot

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"
)

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
	Expert Difficulty = "expert"

	DefaultDelayMS = 450
	MinDelayMS     = 50
	MaxDelayMS     = 2500
)

func Levels() []Difficulty { return []Difficulty{Easy, Medium, Hard, Expert} }

func (d Difficulty) Valid() bool {
	switch d {
	case Easy, Medium, Hard, Expert:
		return true
	default:
		return false
	}
}

type Settings struct {
	Name       string     `json:"name,omitempty"`
	Difficulty Difficulty `json:"difficulty"`
	DelayMS    int        `json:"delayMs,omitempty"`
}

type Limits struct {
	Time  time.Duration
	Nodes int
}

// Strategy accepts a game-owned, copied view. Selection returns an index in
// the legal action list, or -1 to use its first action as the fallback.
type Strategy[V, A any] interface {
	Difficulties() []Difficulty
	Limits(Difficulty) Limits
	LegalActions(V) []A
	Select(V, []A, Difficulty, *rand.Rand, *Budget) int
}

// Budget is local to one decision. Searches yield at each visited node.
type Budget struct {
	context.Context
	remaining int
}

func (b *Budget) Visit() bool {
	if b.remaining == 0 || b.Err() != nil {
		return false
	}
	b.remaining--
	return true
}

func Random(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

type Plan struct {
	Time         time.Duration
	Fallback     json.RawMessage
	JitterMS     int
	selectAction func(context.Context) json.RawMessage
}

func Prepare[V, A any](strategy Strategy[V, A], view V, difficulty Difficulty, seed uint64,
	encode func(A) (json.RawMessage, error),
) (Plan, bool) {
	actions := strategy.LegalActions(view)
	if len(actions) == 0 || len(actions) > 256 {
		return Plan{}, false
	}
	fallback, err := encode(actions[0])
	if err != nil {
		return Plan{}, false
	}
	limits := strategy.Limits(difficulty)
	return Plan{
		Time:     max(time.Millisecond, min(limits.Time, 60*time.Millisecond)),
		Fallback: fallback,
		JitterMS: int(seed % 151),
		selectAction: func(ctx context.Context) json.RawMessage {
			budget := &Budget{Context: ctx, remaining: max(1, min(limits.Nodes, 50_000))}
			index := strategy.Select(view, actions, difficulty, Random(seed), budget)
			if index >= 0 && index < len(actions) {
				if action, err := encode(actions[index]); err == nil {
					return action
				}
			}
			return fallback
		},
	}, true
}

// Decide is also used by strategy tests. Callers set a wall-time deadline.
func (p Plan) Decide(ctx context.Context) json.RawMessage {
	if ctx.Err() != nil {
		return p.Fallback
	}
	return p.selectAction(ctx)
}

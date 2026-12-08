package trivia

import (
	"math/rand/v2"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

// A proposal carries one sampled answer index. It does not identify a correct
// answer and contains no question, bank, future round, or opponent submission.
type proposal int

type simulation struct{}

func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, proposal]{
		Project:  simulate,
		Strategy: simulation{},
	})
}

// Only this owner-side adapter reads the private answer. Each seat uses an
// independent seed and normal validation and speed scoring after its delay.
func simulate(ctx game.Context, _ Settings, s *state, seat game.Participant, level bot.Difficulty, seed uint64) (proposal, bool) {
	if _, locked := s.answers[seat.MemberID]; locked || s.stage != answering || !ctx.Now.Before(s.deadline) {
		return 0, false
	}
	rng := bot.Random(seed ^ 0xa0761d6478bd642f)
	correct := s.questions[s.index].Correct
	if rng.IntN(100) < accuracy(level) {
		return proposal(correct), true
	}
	guess := rng.IntN(3)
	if guess >= correct {
		guess++
	}
	return proposal(guess), true
}

func accuracy(level bot.Difficulty) int {
	switch level {
	case bot.Expert:
		return 88
	case bot.Hard:
		return 70
	case bot.Medium:
		return 50
	default:
		return 30
	}
}

func (simulation) Difficulties() []bot.Difficulty { return bot.Levels() }

func (simulation) Limits(bot.Difficulty) bot.Limits {
	return bot.Limits{Time: 5 * time.Millisecond, Nodes: 1}
}

func (simulation) LegalActions(answer proposal) []Action {
	actions := make([]Action, 4)
	for i := range actions {
		actions[i] = Action{Choice: new((int(answer) + i) % len(actions))}
	}
	return actions
}

func (simulation) Select(proposal, []Action, bot.Difficulty, *rand.Rand, *bot.Budget) int {
	return 0
}

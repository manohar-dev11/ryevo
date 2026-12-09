package dots

import (
	"math/rand/v2"

	"ryevo/internal/bot"
	"ryevo/internal/games/grid"
)

type strategy struct{}

func (strategy) Difficulties() []bot.Difficulty         { return bot.Levels() }
func (strategy) Limits(level bot.Difficulty) bot.Limits { return grid.Limits(level) }

func moves(p position, out []Action) []Action {
	for i := range p.edgeCount() {
		if p.edges[i] == 0 {
			out = append(out, Action{new(i)})
		}
	}
	return out
}

func (strategy) LegalActions(p position) []Action {
	return moves(p, make([]Action, 0, p.remaining))
}

var search = grid.Search[position, Action]{
	Moves: moves,
	Apply: func(p position, a Action) (position, int, int) {
		_, points, threats := p.take(*a.Edge, 1)
		return p, points, threats
	},
	Terminal: func(p position) bool { return p.remaining == 0 },
}

func (strategy) Select(p position, a []Action, d bot.Difficulty, rng *rand.Rand, b *bot.Budget) int {
	return search.Select(p, a, p.seat, p.eligible, d, rng, b)
}

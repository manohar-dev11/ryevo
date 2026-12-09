package sos

import (
	"math/rand/v2"

	"ryevo/internal/bot"
	"ryevo/internal/games/grid"
)

type strategy struct{}

func (strategy) Difficulties() []bot.Difficulty         { return bot.Levels() }
func (strategy) Limits(level bot.Difficulty) bot.Limits { return grid.Limits(level) }

func moves(p position, out []Action) []Action {
	for i := range p.size * p.size {
		if p.cells[i] == 0 {
			cell := new(i)
			out = append(out, Action{cell, "S"}, Action{cell, "O"})
		}
	}
	return out
}
func (strategy) LegalActions(p position) []Action {
	return moves(p, make([]Action, 0, p.remaining*2))
}

var search = grid.Search[position, Action]{
	Moves: moves,
	Apply: func(p position, a Action) (position, int, int) {
		at := *a.Cell
		_, before := p.linesAt(at, nil)
		p.cells[at] = 1
		if a.Letter == "O" {
			p.cells[at] = 2
		}
		points, after := p.linesAt(at, nil)
		p.remaining--
		p.won = p.quick && points > 0
		return p, points, after - before
	},
	Terminal: func(p position) bool { return p.won || p.remaining == 0 },
}

func (strategy) Select(p position, a []Action, d bot.Difficulty, rng *rand.Rand, b *bot.Budget) int {
	return search.Select(p, a, p.seat, p.eligible, d, rng, b)
}

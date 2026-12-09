package grid

import (
	"math/rand/v2"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func Next(seat int, eligible [4]bool) int {
	for offset := 1; offset <= len(eligible); offset++ {
		next := (seat + offset) % len(eligible)
		if eligible[next] {
			return next
		}
	}
	return seat
}

func Eligible(players []game.Participant) (seats [4]bool) {
	for i, p := range players {
		seats[i] = !p.Forfeited
	}
	return seats
}

func Limits(level bot.Difficulty) bot.Limits {
	switch level {
	case bot.Expert:
		return bot.Limits{Time: 35 * time.Millisecond, Nodes: 5500}
	case bot.Hard:
		return bot.Limits{Time: 18 * time.Millisecond, Nodes: 1600}
	default:
		return bot.Limits{Time: 8 * time.Millisecond, Nodes: 256}
	}
}

// Search evaluates local scoring and threats first, then explores short
// continuations. Each acting seat maximizes its own projected advantage.
type Search[P, A any] struct {
	Moves    func(P, []A) []A
	Apply    func(P, A) (P, int, int)
	Terminal func(P) bool
}

type candidate[P any] struct {
	position P
	values   [4]int
	next     int
	priority int
	index    int
}

func (s Search[P, A]) Select(position P, actions []A, seat int, eligible [4]bool, level bot.Difficulty, rng *rand.Rand, budget *bot.Budget) int {
	if level == bot.Easy {
		return rng.IntN(len(actions))
	}
	var roots [8]candidate[P]
	used := s.rank(position, actions, seat, eligible, rng, budget, roots[:])
	if used == 0 || level == bot.Medium {
		return roots[0].index
	}
	selected := roots[0].index
	maxDepth := 2
	if level == bot.Expert {
		maxDepth = 4
	}
	for depth := 2; depth <= maxDepth; depth++ {
		best, index := -1<<30, selected
		for _, root := range roots[:used] {
			values, ok := s.line(root, eligible, depth-1, rng, budget)
			if !ok {
				return selected
			}
			if score := advantage(values, seat, eligible); score > best {
				best, index = score, root.index
			}
		}
		selected = index
	}
	return selected
}

func advantage(values [4]int, seat int, eligible [4]bool) int {
	opponent := -1 << 30
	for i, active := range eligible {
		if i != seat && active {
			opponent = max(opponent, values[i])
		}
	}
	return values[seat] - opponent
}

func (s Search[P, A]) rank(position P, actions []A, seat int, eligible [4]bool, rng *rand.Rand, budget *bot.Budget, best []candidate[P]) int {
	used := 0
	start := rng.IntN(len(actions))
	for offset := range actions {
		if !budget.Visit() {
			break
		}
		i := (start + offset) % len(actions)
		nextPosition, points, threats := s.Apply(position, actions[i])
		next := seat
		if points == 0 {
			next = Next(seat, eligible)
		}
		var value [4]int
		value[seat] = points * 32
		if !s.Terminal(nextPosition) {
			value[next] += threats * 5
		}
		entry := candidate[P]{nextPosition, value, next, advantage(value, seat, eligible), i}
		for j := 0; j < len(best); j++ {
			if j == used || entry.priority > best[j].priority {
				used = min(used+1, len(best))
				copy(best[j+1:used], best[j:used-1])
				best[j] = entry
				break
			}
		}
	}
	return used
}

func (s Search[P, A]) line(root candidate[P], eligible [4]bool, depth int, rng *rand.Rand, budget *bot.Budget) ([4]int, bool) {
	if depth == 0 || s.Terminal(root.position) {
		return root.values, true
	}
	var storage [256]A
	moves := s.Moves(root.position, storage[:0])
	if len(moves) == 0 {
		return root.values, true
	}
	var best [3]candidate[P]
	count := s.rank(root.position, moves, root.next, eligible, rng, budget, best[:])
	score := -1 << 30
	var chosen [4]int
	for _, entry := range best[:count] {
		values, ok := s.line(entry, eligible, depth-1, rng, budget)
		if !ok {
			return chosen, false
		}
		if value := advantage(values, root.next, eligible); value > score {
			score, chosen = value, values
		}
	}
	for i := range chosen {
		chosen[i] += root.values[i]
	}
	return chosen, count > 0
}

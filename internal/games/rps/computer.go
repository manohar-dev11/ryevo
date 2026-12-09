package rps

import (
	"math/rand/v2"
	"time"

	"ryevo/internal/bot"
)

type history struct {
	opponent [7]Choice
	count    int
}
type strategy struct{}

func (strategy) Difficulties() []bot.Difficulty { return bot.Levels() }
func (strategy) Limits(bot.Difficulty) bot.Limits {
	return bot.Limits{Time: 5 * time.Millisecond, Nodes: 16}
}
func (strategy) LegalActions(history) []Action { return []Action{{Rock}, {Paper}, {Scissors}} }
func (strategy) Select(h history, a []Action, level bot.Difficulty, rng *rand.Rand, b *bot.Budget) int {
	if level == bot.Easy || h.count == 0 || rng.IntN(4) == 0 {
		return rng.IntN(len(a))
	}
	last := h.opponent[h.count-1]
	weights := [3]int{1, 1, 1}
	for i, choice := range h.opponent[:h.count] {
		if !b.Visit() {
			break
		}
		mark := index(choice)
		if mark < 0 {
			continue
		}
		weights[mark]++
		if level == bot.Hard || level == bot.Expert {
			weights[mark] += i
		}
		if level == bot.Expert && i > 0 && last != "" && h.opponent[i-1] == last {
			weights[mark] += 5
			if h.count > 1 && i > 1 && h.opponent[i-2] != "" && h.opponent[i-2] == h.opponent[h.count-2] {
				weights[mark] += 6
			}
		}
	}
	roll := rng.IntN(weights[0] + weights[1] + weights[2])
	for i, weight := range weights {
		if roll < weight {
			return (i + 1) % len(a)
		}
		roll -= weight
	}
	return 0
}

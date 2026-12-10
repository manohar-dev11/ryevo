// Package session contains shared helpers for roster scoring and lobby options.
package session

import (
	"ryevo/internal/bot"
	"ryevo/internal/game"

	"time"
)

func Choice(key, label string, names ...string) game.IntegerOption {
	o := game.IntegerOption{Key: key, Label: label, Max: len(names) - 1}
	for i, name := range names {
		o.Choices = append(o.Choices, game.IntegerChoice{Value: i, Label: name})
	}
	return o
}

type Roster struct {
	IDs    []string
	Points []int
	Seat   int
}

func New(s game.Setup) Roster {
	r := Roster{Points: make([]int, len(s.Players)), Seat: int(s.GameIndex % uint64(len(s.Players)))}
	for _, p := range s.Players {
		r.IDs = append(r.IDs, p.MemberID)
	}
	return r
}
func (r Roster) Scores() game.Scores {
	scores := map[string]int{}
	for i, id := range r.IDs {
		scores[id] = r.Points[i]
	}
	return game.Scores{Players: scores}
}
func (r Roster) Current() string { return r.IDs[r.Seat] }
func (r *Roster) Next(players []game.Participant, eligible func(int) bool) {
	for range players {
		r.Seat = (r.Seat + 1) % len(players)
		if !players[r.Seat].Forfeited && (eligible == nil || eligible(r.Seat)) {
			return
		}
	}
}
func Finish(reason game.Reason) *game.Finish {
	return &game.Finish{Outcome: game.Scored, Reason: reason}
}
func Window(now time.Time, seconds int) *game.Window {
	return &game.Window{Actions: true, Kind: game.Turn, Deadline: now.Add(time.Duration(seconds) * time.Second)}
}
func Remaining(players []game.Participant) int {
	count := 0
	for _, player := range players {
		if !player.Forfeited {
			count++
		}
	}
	return count
}

type BotLimits struct{}

func (BotLimits) Difficulties() []bot.Difficulty { return bot.Levels() }
func (BotLimits) Limits(bot.Difficulty) bot.Limits {
	return bot.Limits{Time: 10 * time.Millisecond, Nodes: 2048}
}

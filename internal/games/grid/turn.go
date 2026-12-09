// Package grid provides turn rules shared by the two scoring grid games.
package grid

import (
	"time"

	"ryevo/internal/game"
)

type Turn struct {
	Seat    int
	Seconds int
	Scores  [4]int
}

func (t Turn) Window(now time.Time) *game.Window {
	w := &game.Window{Kind: game.Turn, Actions: true}
	if t.Seconds > 0 {
		w.Deadline = now.Add(time.Duration(t.Seconds) * time.Second)
	}
	return w
}

func (t *Turn) Advance(players []game.Participant) {
	for range players {
		t.Seat = (t.Seat + 1) % len(players)
		if !players[t.Seat].Forfeited {
			return
		}
	}
}

func (t Turn) ScoresFor(ids []string) game.Scores {
	scores := make(map[string]int, len(ids))
	for i, id := range ids {
		scores[id] = t.Scores[i]
	}
	return game.Scores{Players: scores}
}

func (t Turn) Finish(players []game.Participant, reason game.Reason) *game.Finish {
	high, leaders, eligible := -1, 0, 0
	for i, p := range players {
		if p.Forfeited {
			continue
		}
		eligible++
		if t.Scores[i] > high {
			high, leaders = t.Scores[i], 1
		} else if t.Scores[i] == high {
			leaders++
		}
	}
	outcome := game.Win
	if leaders > 1 {
		outcome = game.Scored
		if leaders == eligible {
			outcome = game.Draw
		}
	}
	return &game.Finish{Outcome: outcome, Reason: reason}
}

func (t *Turn) Event(ctx game.Context, event game.Event) (*game.Window, *game.Finish) {
	switch event.Kind {
	case game.Departed:
		remaining := 0
		for _, p := range ctx.Players {
			if !p.Forfeited {
				remaining++
			}
		}
		if remaining == 1 {
			return nil, t.Finish(ctx.Players, game.Forfeit)
		}
		if ctx.Players[t.Seat].Forfeited {
			t.Advance(ctx.Players)
			return t.Window(ctx.Now), nil
		}
	case game.Timeout:
		if event.Timer == game.Turn {
			t.Advance(ctx.Players)
			return t.Window(ctx.Now), nil
		}
	}
	return nil, nil
}

func Begin(setup game.Setup, seconds, starter int) (Turn, []string) {
	ids := make([]string, len(setup.Players))
	for i, p := range setup.Players {
		ids[i] = p.MemberID
	}
	opening := setup.Seed
	if starter == 1 {
		opening = setup.GameIndex
	}
	return Turn{Seat: int(opening % uint64(len(ids))), Seconds: seconds}, ids
}

func Options() []game.IntegerOption {
	return []game.IntegerOption{
		{Key: "turnSeconds", Label: "Turn timer (seconds, 0 for untimed)", Min: 0, Max: 120, Default: 0},
		{Key: "starter", Label: "Starting player", Min: 0, Max: 1, Default: 0, Choices: []game.IntegerChoice{
			{Value: 0, Label: "Random"}, {Value: 1, Label: "Rotate each match"},
		}},
	}
}

func ValidSettings(seconds, starter int) bool {
	return seconds >= 0 && seconds <= 120 && starter >= 0 && starter <= 1
}

func Playing(ctx game.Context, seat game.Participant, turn Turn) bool {
	return ctx.Players[turn.Seat].MemberID == seat.MemberID
}

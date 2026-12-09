package dots

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func setup(t *testing.T) (game.Context, *state) {
	t.Helper()
	ctx := game.Context{Now: time.Unix(1, 0)}
	for _, id := range []string{"a", "b", "c", "d"} {
		ctx.Players = append(ctx.Players, game.Participant{MemberID: id, Connected: true})
	}
	opening, err := (Rules{}).Start(game.Setup{Context: ctx, GameIndex: 2}, Settings{Width: 2, Height: 2, Starter: 1})
	if err != nil {
		t.Fatal(err)
	}
	return ctx, opening.State
}

func draw(t *testing.T, ctx game.Context, s *state, edge int) game.Step[*state] {
	t.Helper()
	p := ctx.Players[s.turn.Seat]
	a := Action{&edge}
	if (Rules{}).ValidateAction(ctx, s, p, a) != nil {
		t.Fatalf("rejected edge %d", edge)
	}
	return (Rules{}).ApplyAction(ctx, s, p, a)
}

func TestDoubleBoxAndExtraTurn(t *testing.T) {
	ctx, s := setup(t)
	if s.turn.Seat != 2 {
		t.Fatalf("rotating starter=%d", s.turn.Seat)
	}
	for _, edge := range []int{0, 1, 2, 3, 6, 8} {
		draw(t, ctx, s, edge)
	}
	seat := s.turn.Seat
	step := draw(t, ctx, s, 7)
	if step.Finish != nil || step.Window == nil || s.turn.Seat != seat ||
		s.turn.Scores[seat] != 2 || s.owners[0] != uint8(seat+1) || s.owners[1] != s.owners[0] || s.boxesLeft != 2 {
		t.Fatalf("edge did not claim two boxes: %+v", s)
	}
	for _, invalid := range []Action{{}, {new(-1)}, {new(12)}, {new(7)}} {
		if (Rules{}).ValidateAction(ctx, s, ctx.Players[seat], invalid) == nil {
			t.Fatalf("accepted %+v", invalid)
		}
	}
	for _, edge := range []int{4, 5, 9, 11} {
		draw(t, ctx, s, edge)
	}
	last := draw(t, ctx, s, 10)
	if last.Finish == nil || s.remaining != 0 || s.boxesLeft != 0 {
		t.Fatalf("final=%+v state=%+v", last, s)
	}
}

func TestSingleClaimAndDraw(t *testing.T) {
	ctx, s := setup(t)
	for _, edge := range []int{0, 2, 6} {
		draw(t, ctx, s, edge)
	}
	seat := s.turn.Seat
	draw(t, ctx, s, 7)
	if s.turn.Seat != seat || s.turn.Scores[seat] != 1 || s.owners[0] != uint8(seat+1) {
		t.Fatal("single box not owned")
	}
	s.turn.Scores = [4]int{1, 1, 1, 1}
	if s.turn.Finish(ctx.Players, game.Completed).Outcome != game.Draw {
		t.Fatal("complete tie should draw")
	}
}

func TestBotTakesDoubleBox(t *testing.T) {
	p := position{width: 2, height: 2, remaining: 12, eligible: [4]bool{true, true, true, true}}
	for _, edge := range []int{0, 1, 2, 3, 6, 8} {
		p.take(edge, 1)
	}
	for _, level := range bot.Levels() {
		a := decide(t, p, level)
		if *a.Edge < 0 || *a.Edge >= p.edgeCount() || p.edges[*a.Edge] != 0 {
			t.Fatalf("%s chose illegal edge %v", level, a)
		}
		if level != bot.Easy && *a.Edge != 7 {
			t.Fatalf("%s missed double claim: %d", level, *a.Edge)
		}
	}
}

func TestMediumAvoidsOpeningABox(t *testing.T) {
	p := position{width: 2, height: 2, remaining: 12, eligible: [4]bool{true, true, true, true}}
	p.take(0, 1)
	p.take(2, 2)
	a := decide(t, p, bot.Medium)
	_, _, threats := p.take(*a.Edge, 3)
	if threats != 0 {
		t.Fatalf("opened a box with edge %d despite safe alternatives", *a.Edge)
	}
}

func decide(t testing.TB, p position, level bot.Difficulty) Action {
	t.Helper()
	plan, ok := bot.Prepare(strategy{}, p, level, 45, func(a Action) (json.RawMessage, error) { return json.Marshal(a) })
	if !ok {
		t.Fatal("no plan")
	}
	ctx, cancel := context.WithTimeout(context.Background(), plan.Time)
	defer cancel()
	var action Action
	if err := json.Unmarshal(plan.Decide(ctx), &action); err != nil {
		t.Fatal(err)
	}
	return action
}

func BenchmarkComputerLarge(b *testing.B) {
	p := position{width: 7, height: 7, remaining: 112, eligible: [4]bool{true, true, true, true}}
	for _, level := range bot.Levels() {
		b.Run(string(level), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				decide(b, p, level)
			}
		})
	}
}

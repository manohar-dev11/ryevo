package sos

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func setup(t *testing.T, c Settings, n int) (game.Context, *state) {
	t.Helper()
	ctx := game.Context{Now: time.Unix(1, 0)}
	for i := range n {
		ctx.Players = append(ctx.Players, game.Participant{MemberID: string(rune('a' + i)), Connected: true})
	}
	opening, err := (Rules{}).Start(game.Setup{Context: ctx}, c)
	if err != nil {
		t.Fatal(err)
	}
	return ctx, opening.State
}

func mark(t *testing.T, ctx game.Context, s *state, cell int, letter string) game.Step[*state] {
	t.Helper()
	p := ctx.Players[s.turn.Seat]
	a := Action{Cell: &cell, Letter: letter}
	if err := (Rules{}).ValidateAction(ctx, s, p, a); err != nil {
		t.Fatal(err)
	}
	return (Rules{}).ApplyAction(ctx, s, p, a)
}

func TestScoresAllDirectionsWithOneMove(t *testing.T) {
	ctx, s := setup(t, Settings{Size: 3}, 4)
	for i := range 9 {
		if i != 4 {
			mark(t, ctx, s, i, "S")
		}
	}
	if s.turn.Seat != 0 {
		t.Fatalf("seat after eight moves = %d", s.turn.Seat)
	}
	step := mark(t, ctx, s, 4, "O")
	if step.Finish == nil || step.Finish.Outcome != game.Win || s.turn.Scores[0] != 4 || len(s.lines) != 4 {
		t.Fatalf("finish=%+v scores=%v lines=%v", step.Finish, s.turn.Scores, s.lines)
	}
	unique := map[int]bool{}
	for _, line := range s.lines {
		if unique[line.ID] || line.Owner != 1 {
			t.Fatalf("invalid line %+v", line)
		}
		unique[line.ID] = true
	}
	if err := (Rules{}).ValidateAction(ctx, s, ctx.Players[0], Action{new(4), "S"}); err == nil {
		t.Fatal("accepted occupied square")
	}
}

func TestClassicExtraTurnAndQuickFinish(t *testing.T) {
	for _, mode := range []int{0, 1} {
		ctx, s := setup(t, Settings{Size: 5, Mode: mode, TurnSeconds: 15}, 3)
		mark(t, ctx, s, 0, "S")
		mark(t, ctx, s, 1, "O")
		before := s.turn.Seat
		scoring := mark(t, ctx, s, 2, "S")
		if (scoring.Finish != nil) != (mode == 1) || s.turn.Seat != before || s.turn.Scores[before] != 1 {
			t.Fatalf("mode %d scoring transition=%+v", mode, scoring)
		}
		if mode == 0 {
			step := mark(t, ctx, s, 3, "O")
			if step.Window == nil || !step.Window.Deadline.Equal(ctx.Now.Add(15*time.Second)) {
				t.Fatalf("extra turn timer: %+v", step.Window)
			}
			mark(t, ctx, s, 4, "S")
			if len(s.lines) != 2 || s.lines[0].To != s.lines[1].From {
				t.Fatalf("overlapping lines %v", s.lines)
			}
		}
	}
}

func TestBoundsDrawAndForfeit(t *testing.T) {
	ctx, s := setup(t, Settings{Size: 3, Mode: 1}, 2)
	for _, at := range []int{-1, 9, 100} {
		if (Rules{}).ValidateAction(ctx, s, ctx.Players[0], Action{&at, "S"}) == nil {
			t.Fatalf("accepted cell %d", at)
		}
	}
	for i := range 9 {
		step := mark(t, ctx, s, i, "O")
		if i == 8 && (step.Finish == nil || step.Finish.Outcome != game.Draw) {
			t.Fatalf("draw=%+v", step.Finish)
		}
	}
	ctx, s = setup(t, Settings{Size: 3}, 3)
	s.turn.Scores = [4]int{4, 4, 2}
	if s.turn.Finish(ctx.Players, game.Completed).Outcome != game.Scored {
		t.Fatal("shared winners not represented")
	}
	ctx.Players[0].Forfeited = true
	step := (Rules{}).OnEvent(ctx, s, game.Event{Kind: game.Departed, Player: ctx.Players[0]})
	if step.Window == nil || s.turn.Seat != 1 {
		t.Fatal("departed seat wasn't skipped")
	}
	step = (Rules{}).OnEvent(ctx, s, game.Event{Kind: game.Timeout, Timer: game.Turn})
	if step.Window == nil || s.turn.Seat != 2 {
		t.Fatal("timed out seat wasn't skipped")
	}
}

func TestComputerTakesImmediateScore(t *testing.T) {
	p := position{size: 3, remaining: 7, eligible: [4]bool{true, true}}
	p.cells[0], p.cells[1] = 1, 2
	for _, level := range bot.Levels() {
		action := decide(t, p, level)
		if *action.Cell < 0 || *action.Cell >= 9 || p.cells[*action.Cell] != 0 ||
			(action.Letter != "S" && action.Letter != "O") {
			t.Fatalf("%s illegal %+v", level, action)
		}
		if level != bot.Easy && (*action.Cell != 2 || action.Letter != "S") {
			t.Fatalf("%s missed score: %+v", level, action)
		}
	}
}

func TestExtraTurnRejectsOldActionAndPreparesAnotherComputerMove(t *testing.T) {
	now := time.Unix(1, 0)
	players := []game.Participant{
		{MemberID: "a", Connected: true, Computer: true},
		{MemberID: "b", Connected: true},
	}
	registry := game.MustRegistry(Rules{}.Registration())
	match, err := game.NewMatch(registry.Lookup("sos"), game.MatchSetup{
		ID: "match", RoomID: "room", Now: now, Players: players,
		Settings: json.RawMessage(`{"size":3,"starter":1}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer match.Close()
	match.Tick(now)
	act := func(id, action string) {
		view := match.View(now, id)
		if err := match.Act(now, id, view.WindowID, view.NextActionSequence, json.RawMessage(action)); err != nil {
			t.Helper()
			t.Fatal(err)
		}
	}
	act("a", `{"cell":0,"letter":"S"}`)
	act("b", `{"cell":1,"letter":"O"}`)
	before, _ := match.ComputerTurn("a")
	act("a", `{"cell":2,"letter":"S"}`)
	after, ok := match.ComputerTurn("a")
	if !ok || after.WindowID <= before.WindowID || after.Sequence <= before.Sequence {
		t.Fatalf("extra turn version: before=%+v after=%+v", before, after)
	}
	if err := match.Act(now, "a", before.WindowID, before.Sequence, json.RawMessage(`{"cell":3,"letter":"O"}`)); !errors.Is(err, game.ErrStale) {
		t.Fatalf("old action = %v", err)
	}
	plan, ok := match.PrepareComputer(now, "a", bot.Expert)
	if !ok {
		t.Fatal("no decision after scoring")
	}
	if err := match.Act(now, "a", after.WindowID, after.Sequence, plan.Decide(t.Context())); err != nil {
		t.Fatalf("next decision was illegal: %v", err)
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
	p := position{size: 10, remaining: 100, eligible: [4]bool{true, true, true, true}}
	for _, level := range bot.Levels() {
		b.Run(string(level), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				decide(b, p, level)
			}
		})
	}
}

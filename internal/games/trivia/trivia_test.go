package trivia

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"ryevo/internal/game"
)

func library(t testing.TB) Rules {
	t.Helper()
	rules, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return rules
}

func quizContext(count int) game.Context {
	ctx := game.Context{Now: time.Unix(100, 0).UTC()}
	for i := range count {
		ctx.Players = append(ctx.Players, game.Participant{MemberID: fmt.Sprintf("player-%d", i), Connected: true})
	}
	return ctx
}

func startQuiz(t testing.TB, rules Rules, ctx game.Context, raw Settings) game.Opening[*state] {
	t.Helper()
	settings, err := rules.Settings(raw)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := rules.Start(game.Setup{Context: ctx, Seed: 17}, settings)
	if err != nil {
		t.Fatal(err)
	}
	return initial
}

func TestBundledQuestionsAndConfiguration(t *testing.T) {
	rules := library(t)
	if len(rules.bank) != 160 {
		t.Fatalf("bank contains %d questions", len(rules.bank))
	}
	for category := 1; category < len(categories); category++ {
		s := startQuiz(t, rules, quizContext(2), Settings{Category: &category, Count: new(20)}).State
		seen := make(map[string]bool)
		for _, item := range s.questions {
			if seen[item.ID] || item.Category != categories[category].key {
				t.Fatal("question repeated or category selection was ignored")
			}
			seen[item.ID] = true
			for _, original := range rules.bank {
				if original.ID == item.ID && item.Choices[item.Correct] != original.Choices[original.Correct] {
					t.Fatal("answer key did not follow the shuffled choices")
				}
			}
		}
		for difficulty := 1; difficulty < len(difficulties); difficulty++ {
			five := startQuiz(t, rules, quizContext(2), Settings{Category: &category, Difficulty: &difficulty, Count: new(5)})
			for _, item := range five.State.questions {
				if item.Difficulty != difficulties[difficulty].key {
					t.Fatal("difficulty selection was ignored")
				}
			}
		}
	}
	for _, settings := range []Settings{
		{Count: new(6)}, {Seconds: new(25)}, {Difficulty: new(4)}, {Category: new(-1)},
		{Reveal: new(1)}, {Intermission: new(11)}, {Category: new(2), Difficulty: new(1), Count: new(10)},
	} {
		if _, err := rules.Settings(settings); !errors.Is(err, game.ErrInput) {
			t.Fatal("invalid or unavailable settings were accepted")
		}
	}
}

func TestTriviaPrivateProjectionsAndScoring(t *testing.T) {
	rules := library(t)
	ctx := quizContext(3)
	start := startQuiz(t, rules, ctx, Settings{Seconds: new(10), Reveal: new(2), Intermission: new(1)})
	s := start.State
	a, b, c := ctx.Players[0], ctx.Players[1], ctx.Players[2]
	correct := s.questions[0].Correct
	wrong := (correct + 1) % 4
	answer := Action{Choice: &correct}
	if err := rules.ValidateAction(ctx, s, a, Action{Choice: new(4)}); err == nil {
		t.Fatal("accepted an invalid answer index")
	}
	rules.ApplyAction(ctx, s, a, answer)
	if err := rules.ValidateAction(ctx, s, a, answer); err == nil {
		t.Fatal("accepted a second answer")
	}
	own := rules.PlayerView(ctx, s, a)
	if own.OwnChoice == nil || *own.OwnChoice != correct || own.Submitted != 1 || own.Standings[0].Score != 0 {
		t.Fatal("player did not recover a private lock, or score leaked before reveal")
	}
	for _, v := range []any{rules.SpectatorView(ctx, s), rules.PlayerView(ctx, s, b)} {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{`"correct"`, `"reveal"`, `"ownChoice"`, s.questions[1].Prompt} {
			if strings.Contains(string(raw), private) {
				t.Fatal("unreleased answer or future question leaked")
			}
		}
	}
	ctx.Now = ctx.Now.Add(5 * time.Second)
	second := rules.ApplyAction(ctx, s, b, answer)
	if second.Window != nil {
		t.Fatal("independent submissions should share one action window")
	}
	show := rules.ApplyAction(ctx, s, c, Action{Choice: &wrong})
	reveal := rules.SpectatorView(ctx, s)
	if show.Window == nil || show.Window.Actions || show.Window.Deadline.Sub(ctx.Now) != 2*time.Second ||
		reveal.Reveal == nil || reveal.Reveal.Correct != correct || reveal.Reveal.Earned[a.MemberID] != 150 ||
		reveal.Reveal.Earned[b.MemberID] != 125 || reveal.Reveal.Earned[c.MemberID] != 0 ||
		reveal.Standings[0].Rank != 1 || reveal.Standings[1].Rank != 2 || reveal.Standings[2].Rank != 3 {
		t.Fatal("early reveal and speed bonus did not match server receipt times")
	}
	breakWindow := rules.OnEvent(ctx, s, game.Event{Kind: game.Timeout, Timer: game.Intermission})
	gap := rules.SpectatorView(ctx, s)
	if breakWindow.Window.Deadline.Sub(ctx.Now) != time.Second || gap.Stage != breakTime || gap.Prompt != "" {
		t.Fatal("intermission exposed the next question")
	}
	rules.OnEvent(ctx, s, game.Event{Kind: game.Timeout, Timer: game.Intermission})
	if v := rules.PlayerView(ctx, s, a); v.OwnChoice != nil || v.Number != 2 || v.Reveal != nil {
		t.Fatal("a new round retained the previous action or result")
	}
}

func TestTwelveSeatsTimerDepartureAndTies(t *testing.T) {
	rules := library(t)
	ctx := quizContext(12)
	settings, err := rules.Settings(Settings{Count: new(5), Seconds: new(10), Intermission: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	reg := game.MustRegistry(game.Register(rules))
	matchSetup := game.MatchSetup{ID: "match", RoomID: "room", Players: ctx.Players, Now: ctx.Now, Settings: data}
	match, err := game.NewMatch(reg.Lookup(key), matchSetup)
	if err != nil {
		t.Fatal(err)
	}
	matchSetup.Players = append(matchSetup.Players, game.Participant{MemberID: "overflow", Connected: true})
	if _, err := game.NewMatch(reg.Lookup(key), matchSetup); !errors.Is(err, game.ErrInput) {
		t.Fatal("a thirteenth player was admitted")
	}
	match.Tick(ctx.Now)
	actor := ctx.Players[0].MemberID
	first := match.View(ctx.Now, actor)
	if err := match.Act(ctx.Now, "spectator", first.WindowID, 1, json.RawMessage(`{"choice":0}`)); !errors.Is(err, game.ErrSeat) {
		t.Fatalf("spectator answer: %v", err)
	}
	if err := match.Act(ctx.Now, actor, first.WindowID, 1, json.RawMessage(`{"choice":0,"points":150}`)); !errors.Is(err, game.ErrInput) {
		t.Fatalf("client score accepted: %v", err)
	}
	match.PlayerEvent(ctx.Now, actor, game.Disconnected)
	recovered := ctx.Now.Add(time.Second)
	match.PlayerEvent(recovered, actor, game.Connected)
	if v := match.View(recovered, actor); v.Timer == nil || !v.Timer.Deadline.Equal(first.Timer.Deadline) || v.NextActionSequence != 1 {
		t.Fatal("reconnection did not recover the same shared deadline")
	}
	if err := match.Act(match.Deadline(), actor, first.WindowID, 1, json.RawMessage(`{"choice":0}`)); !errors.Is(err, game.ErrStale) {
		t.Fatalf("expired answer: %v", err)
	}
	match.PlayerEvent(recovered, actor, game.Departed)
	for range 10 {
		deadline := match.Deadline()
		if deadline.IsZero() {
			t.Fatal("quiz ended before all five questions resolved")
		}
		match.Tick(deadline)
	}
	result := match.View(ctx.Now, "spectator").Result
	if result == nil || result.Outcome != game.Scored || len(result.Participants) != 12 || len(result.Winners) != 11 ||
		result.Participants[0].Rank != 0 || !result.Participants[0].Forfeited {
		t.Fatal("timed-out quiz did not produce tied leaders and a forfeited seat")
	}
	for _, standing := range result.Participants[1:] {
		if standing.Rank != 1 || standing.Score != 0 {
			t.Fatal("missed answers should tie at zero")
		}
	}
}

func BenchmarkTwelvePlayerTriviaRound(b *testing.B) {
	rules := library(b)
	ctx := quizContext(12)
	quiz := startQuiz(b, rules, ctx, Settings{Count: new(5)})
	b.ReportAllocs()
	for b.Loop() {
		s := quiz.State
		clear(s.points)
		s.open(ctx.Now)
		answer := Action{Choice: &s.questions[0].Correct}
		for _, p := range ctx.Players {
			rules.ApplyAction(ctx, s, p, answer)
			view := rules.PlayerView(ctx, s, p)
			_, _ = json.Marshal(view)
		}
		for range 4 {
			_, _ = json.Marshal(rules.SpectatorView(ctx, s))
		}
	}
}

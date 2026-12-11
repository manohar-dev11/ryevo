package wordchain

import (
	"context"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"strings"
	"testing"
	"time"
)

func TestEnglishRules(t *testing.T) {
	for _, bad := range []string{"   ", "a-b", "hôtel", "a\xff", strings.Repeat("x", 65)} {
		if normalize(bad) != "" {
			t.Fatal("invalid input", bad)
		}
	}
	if !english.Contains(normalize("  ApPle ")) || english.Contains("bnkzz") {
		t.Fatal("dictionary")
	}
	r := Rules{}
	p := []game.Participant{{MemberID: "one", Connected: true}, {MemberID: "two", Connected: true}}
	c := game.Context{Now: time.Unix(100, 0), Players: p}
	for mode := range 3 {
		cfg, err := r.Settings(Settings{Mode: mode, Letter: 1, Lives: 1})
		if err != nil {
			t.Fatal(err)
		}
		opening, _ := r.Start(game.Setup{Context: c}, cfg)
		s := opening.State
		if r.ValidateAction(c, s, p[1], Action{"apple"}) == nil {
			t.Fatal("wrong seat")
		}
		r.ApplyAction(c, s, p[0], Action{" Apple "})
		if s.letter != 'e' || s.valid("apple") || s.valid("goat") {
			t.Fatal("chain")
		}
		if mode == 2 && s.Points[0] != 3 {
			t.Fatal(s.Points)
		}
		if mode == 1 {
			step := r.ApplyAction(c, s, p[1], Action{"wrong"})
			if step.Finish == nil || s.lives[1] != 0 {
				t.Fatal("survival")
			}
		}
	}
	for _, level := range bot.Levels() {
		reg := r.Registration()
		m, err := game.NewMatch(&reg, game.MatchSetup{ID: "m", RoomID: "r", Now: c.Now, Players: []game.Participant{{MemberID: "one", Connected: true, Computer: true}, p[1]}})
		if err != nil {
			t.Fatal(err)
		}
		m.Tick(c.Now)
		if plan, ok := m.PrepareComputer(c.Now, "one", level); ok {
			if err := m.Act(c.Now, "one", 1, 1, plan.Decide(context.Background())); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.Act(c.Now.Add(time.Hour), "one", 1, 1, []byte(`{"word":"apple"}`)); err == nil {
			t.Fatal("late move")
		}
	}
}
func BenchmarkDictionaryLoad(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = load(words)
	}
}
func BenchmarkDictionaryLookup(b *testing.B) {
	for b.Loop() {
		if !english.Contains("apple") {
			b.Fatal("missing")
		}
	}
}

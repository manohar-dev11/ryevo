package memory

import (
	"encoding/json"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"slices"
	"testing"
	"time"
)

func TestBoardAndObservation(t *testing.T) {
	r := Rules{}
	p := []game.Participant{{MemberID: "a"}, {MemberID: "b"}}
	c := game.Context{Now: time.Now(), Players: p}
	for size := range boards {
		cfg, _ := r.Settings(Settings{Board: size})
		o, _ := r.Start(game.Setup{Context: c, Seed: 3}, cfg)
		s := o.State
		other, _ := r.Start(game.Setup{Context: c, Seed: 4}, cfg)
		if slices.Equal(s.deck, other.State.deck) {
			t.Fatal("shuffle")
		}
		pairs := map[int][]int{}
		for i, v := range s.deck {
			pairs[v] = append(pairs[v], i)
		}
		for _, v := range pairs {
			if len(v) != 2 {
				t.Fatal("pair count")
			}
		}
		initial := observe(s, bot.Expert, 0)
		for i, v := range initial.known {
			if v != 0 || r.SpectatorView(c, s).Cards[i] != 0 {
				t.Fatal("hidden information")
			}
		}
		first := 0
		otherCard := 0
		for s.deck[otherCard] == s.deck[first] {
			otherCard++
		}
		r.ApplyAction(c, s, p[0], Action{&first})
		if r.ValidateAction(c, s, p[0], Action{&first}) == nil {
			t.Fatal("repeat")
		}
		step := r.ApplyAction(c, s, p[0], Action{&otherCard})
		if step.Window.Kind != game.Reveal || step.Window.Actions || r.ValidateAction(c, s, p[0], Action{new(3)}) == nil {
			t.Fatal("reveal lock")
		}
		r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Reveal})
		k := observe(s, bot.Expert, 0)
		if k.known[first] != s.deck[first] || k.known[otherCard] != s.deck[otherCard] || s.visible[first] != 0 {
			t.Fatal("recall")
		}
		for _, pair := range pairs {
			for _, i := range pair {
				a := Action{new(i)}
				if err := r.ValidateAction(c, s, p[1], a); err != nil {
					t.Fatal(err)
				}
				step = r.ApplyAction(c, s, p[1], a)
			}
			if r.ValidateAction(c, s, p[1], Action{&pair[0]}) == nil {
				t.Fatal("claimed selection")
			}
		}
		if s.remaining != 0 || step.Finish == nil || s.Points[1] != len(pairs) {
			t.Fatal("full board")
		}
	}
}
func TestPrivateShuffleCannotChangeRecall(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Now(), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}}}
	cfg, _ := r.Settings(Settings{})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	r.ApplyAction(c, s, c.Players[0], Action{new(0)})
	before := observe(s, bot.Expert, 4)
	slices.Reverse(s.deck[1:])
	after := observe(s, bot.Expert, 4)
	if !slices.Equal(before.known, after.known) || !slices.Equal(before.visible, after.visible) {
		t.Fatal("hidden permutation influenced bot input")
	}
	step := r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Turn})
	if s.visible[0] != 0 || s.Seat != 1 || step.Window == nil {
		t.Fatal("incomplete turn did not expire")
	}
}
func BenchmarkLargestBoardProjection(b *testing.B) {
	r := Rules{}
	c := game.Context{Players: make([]game.Participant, 6)}
	cfg, _ := r.Settings(Settings{Board: 3})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	b.ReportAllocs()
	for b.Loop() {
		data, _ := json.Marshal(r.SpectatorView(c, o.State))
		b.ReportMetric(float64(len(data)), "bytes/view")
	}
}

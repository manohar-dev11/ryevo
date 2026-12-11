package typing

import (
	"ryevo/internal/game"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPassagesAndProgress(t *testing.T) {
	if len(passages) != 104 {
		t.Fatal(len(passages))
	}
	seen := map[string]bool{}
	for _, p := range passages {
		if seen[p] || len(p) < 24 {
			t.Fatal(p)
		}
		seen[p] = true
		for _, c := range p {
			if c < 32 || c > 126 {
				t.Fatal("inaccessible character", c)
			}
		}
	}
	r := Rules{}
	players := []game.Participant{{MemberID: "a"}, {MemberID: "b"}}
	c := game.Context{Players: players, Now: time.Unix(1000, 0)}
	cfg, _ := r.Settings(Settings{Mode: 1})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	c.Now = c.Now.Add(time.Second)
	a := Action{new(0), "~" + s.passage[:5]}
	if err := r.ValidateAction(c, s, players[0], a); err != nil {
		t.Fatal(err)
	}
	r.ApplyAction(c, s, players[0], a)
	if x := s.progress[0]; x.Correct != 5 || x.Errors != 1 || x.Accuracy != 83 || x.WPM != 60 {
		t.Fatal(x)
	}
	if r.PlayerView(c, s, players[0]).Progress[0] != s.progress[0] {
		t.Fatal("recovery")
	}
	for _, a := range []Action{{new(0), "x"}, {new(5), "x"}, {new(5), strings.Repeat("x", 25)}} {
		if r.ValidateAction(c, s, players[0], a) == nil {
			t.Fatal("invalid progress")
		}
	}
	c.Now = c.Now.Add(time.Second)
	for _, p := range players {
		for {
			idx := slices.Index(s.IDs, p.MemberID)
			at := s.progress[idx].Correct
			if at == len(s.passage) {
				break
			}
			c.Now = c.Now.Add(time.Second)
			a := Action{new(at), s.passage[at:min(at+8, len(s.passage))]}
			if err := r.ValidateAction(c, s, p, a); err != nil {
				t.Fatal(err)
			}
			r.ApplyAction(c, s, p, a)
		}
	}
	if s.Points[0] <= s.Points[1] || s.progress[0].Flagged || !s.done(c) {
		t.Fatal("rank")
	}
}
func TestSuspiciousPace(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Now(), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}}}
	cfg, _ := r.Settings(Settings{})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	r.ApplyAction(c, s, c.Players[0], Action{new(0), s.passage[:24]})
	if !r.Results(s).Unranked["a"] {
		t.Fatal("pace")
	}
}
func TestCompletionTiesAndClock(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Unix(5000, 0), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}}}
	cfg, _ := r.Settings(Settings{Mode: 1})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	for at := 0; at < len(s.passage); at += 8 {
		c.Now = c.Now.Add(time.Second)
		for _, player := range c.Players {
			a := Action{new(at), s.passage[at:min(len(s.passage), at+8)]}
			if err := r.ValidateAction(c, s, player, a); err != nil {
				t.Fatal(err)
			}
			step := r.ApplyAction(c, s, player, a)
			if step.Finish != nil && (player.MemberID != "b" || at+8 < len(s.passage)) {
				t.Fatal("early finish")
			}
		}
	}
	ranks := game.PlayerStandings(c.Players, r.Results(s).Players)
	if ranks[0].Rank != 1 || ranks[1].Rank != 1 || s.progress[0].FinishMS != s.progress[1].FinishMS {
		t.Fatal("equal finish times should share rank")
	}
	c.Now = c.Now.Add(time.Minute)
	view := r.PlayerView(c, s, c.Players[0])
	if view.Progress[0].WPM != s.progress[0].WPM {
		t.Fatal("completed WPM changed")
	}
}
func BenchmarkValidatedBatch(b *testing.B) {
	r := Rules{}
	c := game.Context{Now: time.Now(), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}}}
	cfg, _ := r.Settings(Settings{})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	a := Action{new(0), o.State.passage[:8]}
	b.ReportAllocs()
	for b.Loop() {
		s := o.State
		s.progress[0] = Progress{}
		s.last[0] = time.Time{}
		if err := r.ValidateAction(c, s, c.Players[0], a); err != nil {
			b.Fatal(err)
		}
		r.ApplyAction(c, s, c.Players[0], a)
	}
}

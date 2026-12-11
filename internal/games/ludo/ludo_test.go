package ludo

import (
	"ryevo/internal/game"
	"slices"
	"testing"
	"time"
)

func TestEntryCaptureHomeAndBlockade(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Unix(20, 0), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}, {MemberID: "c"}, {MemberID: "d"}}}
	cfg, _ := r.Settings(Settings{Mode: 1, Blockades: 1})
	o, _ := r.Start(game.Setup{Context: c, Seed: 4}, cfg)
	s := o.State
	s.die = 5
	if len(s.legal()) != 0 {
		t.Fatal("yard entry without six")
	}
	s.die = 6
	r.ApplyAction(c, s, c.Players[0], Action{Token: new(0)})
	if s.tokens[0][0] != 0 || s.Seat != 0 {
		t.Fatal("six should enter and retain turn")
	}
	s.tokens[1][0], s.tokens[1][1] = 43, 43
	s.die = 4
	if slices.Contains(s.legal(), 0) {
		t.Fatal("blocked capture")
	}
	s.tokens[1][1] = -1
	s.Points[1] = 44
	r.ApplyAction(c, s, c.Players[0], Action{Token: new(0)})
	if s.tokens[1][0] != -1 || s.Seat != 0 {
		t.Fatal("capture or bonus")
	}
	s.tokens[0][0], s.tokens[0][1] = 56, 57
	s.die = 2
	if len(s.legal()) != 0 {
		t.Fatal("overshoot accepted")
	}
	s.die = 1
	if step := r.ApplyAction(c, s, c.Players[0], Action{Token: new(0)}); step.Finish == nil || s.places[0] != 1 {
		t.Fatal("exact home should win")
	}
}

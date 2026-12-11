package drawguess

import (
	"encoding/json"
	"ryevo/internal/game"
	"strings"
	"testing"
	"time"
)

func TestHiddenPromptStrokeReconnectAndScores(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Unix(100, 0), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}, {MemberID: "c"}}}
	cfg, _ := r.Settings(Settings{Mode: 2, Words: "apple,cat,kite"})
	o, _ := r.Start(game.Setup{Context: c, Seed: 2}, cfg)
	s := o.State
	if len(bank(Settings{})) < 300 {
		t.Fatal("prompt bank")
	}
	if v := r.SpectatorView(c, s); v.Word != "" || v.Reveal != nil {
		t.Fatal("spectator leakage")
	}
	stroke := Action{Stroke: &Stroke{Color: 0, Width: 8, Points: []int{50, 50, 200, 200}}}
	if r.ValidateAction(c, s, c.Players[1], stroke) == nil {
		t.Fatal("guesser can draw")
	}
	if err := r.ValidateAction(c, s, c.Players[0], stroke); err != nil {
		t.Fatal(err)
	}
	r.ApplyAction(c, s, c.Players[0], stroke)
	if len(r.PlayerView(c, s, c.Players[1]).Strokes) != 1 {
		t.Fatal("reconnect state")
	}
	guess := Action{Guess: " " + strings.ToUpper(s.word) + " "}
	if err := r.ValidateAction(c, s, c.Players[1], guess); err != nil {
		t.Fatal(err)
	}
	r.ApplyAction(c, s, c.Players[1], guess)
	if v := r.PlayerView(c, s, c.Players[1]); !v.OwnCorrect || v.Word != "" || v.Reveal != nil {
		t.Fatal("incorrect private feedback")
	}
	if r.ValidateAction(c, s, c.Players[1], guess) == nil {
		t.Fatal("duplicate answer")
	}
	if step := r.ApplyAction(c, s, c.Players[2], guess); step.Window.Kind != game.Reveal || s.Points[0] != 100 || s.Points[1] != 200 {
		t.Fatal("score", s.Points)
	}
}
func BenchmarkBoundedDrawingView(b *testing.B) {
	r := Rules{}
	c := game.Context{Now: time.Unix(100, 0), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}, {MemberID: "c"}}}
	cfg, _ := r.Settings(Settings{})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	for left := maxPoints; left > 0; left -= 64 {
		points := make([]int, 2*min(64, left))
		for i := range points {
			points[i] = 991 + i%9
		}
		o.State.strokes = append(o.State.strokes, Stroke{Color: 0, Width: 12, Points: points})
	}
	b.ReportAllocs()
	for b.Loop() {
		data, err := json.Marshal(r.SpectatorView(c, o.State))
		if err != nil {
			b.Fatal(err)
		}
		b.ReportMetric(float64(len(data)), "bytes/view")
	}
}

func TestSkipAndInputBounds(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Unix(100, 0), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}, {MemberID: "c"}}}
	cfg, _ := r.Settings(Settings{})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	if validStroke(&Stroke{Color: 0, Width: 1, Points: []int{-1, 0, 1000, 1001}}) {
		t.Fatal("invalid geometry")
	}
	if _, err := r.Settings(Settings{Mode: 2, Words: "one,one,three"}); err == nil {
		t.Fatal("accepted duplicate prompt")
	}
	step := r.OnEvent(c, s, game.Event{Kind: game.HostSkipped})
	if step.Window.Kind != game.Round || s.reveal != nil || s.index != 1 {
		t.Fatal("skip leaked answer")
	}
}

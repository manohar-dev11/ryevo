package chessgame

import (
	"github.com/corentings/chess/v2"
	"ryevo/internal/game"
	"testing"
	"time"
)

func TestOpeningPerftAndMate(t *testing.T) {
	pos := chess.NewGame().Position()
	n := 0
	for _, move := range pos.ValidMoves() {
		n += len(pos.Update(&move).ValidMoves())
	}
	if n != 400 || len(pos.ValidMoves()) != 20 {
		t.Fatalf("perft depth 2 = %d", n)
	}
	r := Rules{}
	c := game.Context{Now: time.Unix(10, 0), Players: []game.Participant{{MemberID: "a"}, {MemberID: "b"}}}
	cfg, _ := r.Settings(Settings{Colors: 1, Clock: 3})
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	var step game.Step[*state]
	for i, move := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		p := c.Players[i%2]
		c.Now = c.Now.Add(time.Second)
		a := Action{Move: move}
		if err := r.ValidateAction(c, s, p, a); err != nil {
			t.Fatal(move, err)
		}
		step = r.ApplyAction(c, s, p, a)
	}
	if step.Finish == nil || s.Points[1] != 1 || !s.check || s.remaining[0] != 182*time.Second {
		t.Fatal("mate or clock", s.remaining)
	}
}
func TestSpecialMovesAndTimeoutMaterial(t *testing.T) {
	for _, scenario := range []struct{ fen, move string }{
		{"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1", "e1g1"},
		{"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", "e5d6"},
		{"4k3/P7/8/8/8/8/8/4K3 w - - 0 1", "a7a8n"},
	} {
		opt, err := chess.FEN(scenario.fen)
		if err != nil {
			t.Fatal(err)
		}
		s := state{board: chess.NewGame(opt)}
		if _, ok := s.find(scenario.move); !ok {
			t.Fatal(scenario.move)
		}
	}
	opt, _ := chess.FEN("4k3/8/8/8/8/8/2N5/4K3 w - - 0 1")
	s := state{board: chess.NewGame(opt)}
	if s.canMate(chess.White) || s.canMate(chess.Black) {
		t.Fatal("lone minor and kings")
	}
}

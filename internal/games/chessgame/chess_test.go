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

func TestKiwipetePerft(t *testing.T) {
	opt, err := chess.FEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	var perft func(*chess.Position, int) int
	perft = func(pos *chess.Position, depth int) int {
		if depth == 0 {
			return 1
		}
		nodes := 0
		for _, move := range pos.ValidMoves() {
			nodes += perft(pos.Update(&move), depth-1)
		}
		return nodes
	}
	pos := chess.NewGame(opt).Position()
	for depth, want := range []int{48, 2039, 97862} {
		if got := perft(pos, depth+1); got != want {
			t.Fatalf("depth %d = %d, want %d", depth+1, got, want)
		}
	}
}

func TestProposedRepetitionClaimAndDecline(t *testing.T) {
	r := Rules{}
	players := []game.Participant{{MemberID: "white"}, {MemberID: "black"}}
	ctx := game.Context{Now: time.Unix(10, 0), Players: players}
	settings, _ := r.Settings(Settings{Colors: 1, Clock: 8})
	opening, _ := r.Start(game.Setup{Context: ctx}, settings)
	s := opening.State
	play := func(p game.Participant, a Action) game.Step[*state] {
		t.Helper()
		if err := r.ValidateAction(ctx, s, p, a); err != nil {
			t.Fatalf("%+v: %v", a, err)
		}
		return r.ApplyAction(ctx, s, p, a)
	}
	play(players[0], Action{Control: "offer"})
	if r.ValidateAction(ctx, s, game.Participant{MemberID: "spectator"}, Action{Control: "accept"}) == nil {
		t.Fatal("spectator accepted the offer")
	}
	play(players[1], Action{Control: "decline"})
	if s.offer != "" || s.remaining[0] != 120*time.Second || s.increment != time.Second {
		t.Fatal("decline or 2+1 preset applied incorrectly")
	}
	for i, move := range []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1"} {
		play(players[i%2], Action{Move: move})
	}
	claim := Action{Control: "claim", Move: "f6g8"}
	if s.canClaim("") || r.ValidateAction(ctx, s, players[0], claim) == nil ||
		r.ValidateAction(ctx, s, game.Participant{MemberID: "spectator"}, claim) == nil {
		t.Fatal("premature claim or unauthorized claimant")
	}
	fen := s.board.FEN()
	result := play(players[1], claim)
	if result.Finish == nil || result.Finish.Outcome != game.Draw || s.board.FEN() != fen || len(s.uci) != 7 {
		t.Fatal("claim should end the game without recording the proposed move")
	}
	if r.ValidateAction(ctx, s, players[1], Action{Move: "f6g8"}) == nil {
		t.Fatal("accepted a move after the claim finished the game")
	}
}

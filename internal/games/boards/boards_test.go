package boards

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"ryevo/internal/game"
)

func opening(t *testing.T, rules Rules, best, seconds int) (game.Context, game.Opening[*state]) {
	t.Helper()
	ctx := game.Context{Now: time.Unix(0, 0).UTC(), Players: []game.Participant{
		{MemberID: "jade", Connected: true}, {MemberID: "coral", Connected: true},
	}}
	value, err := rules.Start(game.Setup{Context: ctx}, Settings{BestOf: &best, TurnSeconds: &seconds})
	if err != nil {
		t.Fatal(err)
	}
	return ctx, value
}

func play(t *testing.T, rules Rules, ctx game.Context, s *state, action Action) game.Step[*state] {
	t.Helper()
	actor := ctx.Players[s.turn]
	if err := rules.ValidateAction(ctx, s, actor, action); err != nil {
		t.Fatal(err)
	}
	return rules.ApplyAction(ctx, s, actor, action)
}

func TestEveryWinningLine(t *testing.T) {
	for _, rules := range []Rules{TicTacToe(), FourInARow()} {
		t.Run(rules.key, func(t *testing.T) {
			lines := 0
			for row := range rules.rows {
				for col := range rules.columns {
					for _, dir := range [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
						y, x := row+(rules.chain-1)*dir[0], col+(rules.chain-1)*dir[1]
						if y < 0 || y >= rules.rows || x < 0 || x >= rules.columns {
							continue
						}
						lines++
						for mark := 1; mark <= 2; mark++ {
							var s state
							for step := range rules.chain {
								s.board[(row+step*dir[0])*rules.columns+col+step*dir[1]] = mark
							}
							for step := range rules.chain {
								cell := (row+step*dir[0])*rules.columns + col + step*dir[1]
								if got := rules.winningCells(&s, cell); len(got) != rules.chain {
									t.Fatalf("line from (%d,%d), direction %v, mark %d: %v", row, col, dir, mark, got)
								}
							}
						}
					}
				}
			}
			want := 8
			if rules.gravity {
				want = 69
			}
			if lines != want {
				t.Fatalf("checked %d lines, want %d", lines, want)
			}
		})
	}
}

func TestTicTacToeDrawAndIllegalMoves(t *testing.T) {
	rules := TicTacToe()
	ctx, start := opening(t, rules, 1, 0)
	s := start.State
	if !start.Window.Actions || !start.Window.Deadline.IsZero() {
		t.Fatal("untimed play should have an open action window")
	}
	for _, move := range []Action{{}, {Cell: new(-1)}, {Cell: new(9)}, {Column: new(0)}, {Cell: new(0), Column: new(0)}} {
		if err := rules.ValidateAction(ctx, s, ctx.Players[0], move); err == nil {
			t.Fatalf("accepted malformed Tic-Tac-Toe move %+v", move)
		}
	}
	if err := rules.ValidateAction(ctx, s, ctx.Players[1], Action{Cell: new(0)}); err == nil {
		t.Fatal("accepted an out-of-turn mark")
	}
	moves := []int{0, 1, 2, 4, 3, 5, 7, 6, 8}
	for i, cell := range moves {
		play(t, rules, ctx, s, Action{Cell: &cell})
		if i == 0 && rules.ValidateAction(ctx, s, ctx.Players[1], Action{Cell: &cell}) == nil {
			t.Fatal("accepted an occupied square")
		}
	}
	if s.review != "draw" || s.wins != [2]int{} || rules.ValidateAction(ctx, s, ctx.Players[s.turn], Action{Cell: new(8)}) == nil {
		t.Fatal("full draw or terminal action was handled incorrectly")
	}
	if got := rules.OnEvent(ctx, s, game.Event{Kind: game.Timeout, Timer: game.Intermission}).Finish; got == nil || got.Outcome != game.Draw {
		t.Fatal("draw did not finish the series")
	}
}

func TestFourInARowGravityAndDraw(t *testing.T) {
	rules := FourInARow()
	ctx, start := opening(t, rules, 1, 30)
	s := start.State
	for row := 5; row >= 0; row-- {
		play(t, rules, ctx, s, Action{Column: new(3)})
		if s.last != row*7+3 || s.board[s.last] == 0 {
			t.Fatalf("gravity landed on %d for row %d", s.last, row)
		}
	}
	for _, move := range []Action{{Column: new(3)}, {Column: new(-1)}, {Column: new(7)}, {Cell: new(0)}} {
		if err := rules.ValidateAction(ctx, s, ctx.Players[s.turn], move); err == nil {
			t.Fatal("accepted a full, out-of-bounds, or wrongly shaped move")
		}
	}

	s = &state{
		board: [42]int{
			1, 1, 2, 2, 1, 1, 0, 2, 2, 1, 1, 2, 2, 1,
			1, 1, 2, 2, 1, 1, 2, 2, 2, 1, 1, 2, 2, 1,
			1, 1, 2, 2, 1, 1, 2, 2, 2, 1, 1, 2, 2, 1,
		},
		roster: start.State.roster, round: 1, bestOf: 1, played: 41, turn: 1,
	}
	play(t, rules, ctx, s, Action{Column: new(6)})
	for cell := range s.board {
		if len(rules.winningCells(s, cell)) != 0 {
			t.Fatal("draw fixture has a winning line")
		}
	}
	if s.last != 6 || s.review != "draw" {
		t.Fatal("filled board did not draw")
	}
}

func TestBestOfSeriesAndAlternatingOpeners(t *testing.T) {
	for _, rules := range []Rules{TicTacToe(), FourInARow()} {
		for _, best := range []int{1, 3, 5} {
			t.Run(fmt.Sprintf("%s/%d", rules.key, best), func(t *testing.T) {
				ctx, start := opening(t, rules, best, 10)
				s := start.State
				for round := 1; round <= (best+1)/2; round++ {
					if s.turn != (round-1)%2 || s.round != round || s.played != 0 {
						t.Fatal("series did not clear its board and alternate openers")
					}
					if s.turn == 0 {
						move := Action{Cell: new(0)}
						if rules.gravity {
							move = Action{Column: new(0)}
						}
						play(t, rules, ctx, s, move)
					}
					ctx.Now = s.deadline
					review := rules.OnEvent(ctx, s, game.Event{Kind: game.Timeout, Timer: game.Turn})
					if review.Window == nil || review.Window.Actions || s.review != "timeout" || s.roundWinner != 1 {
						t.Fatal("turn timeout did not award the round to the waiting player")
					}
					ctx.Now = review.Window.Deadline
					next := rules.OnEvent(ctx, s, game.Event{Kind: game.Timeout, Timer: game.Intermission})
					if round == (best+1)/2 {
						if next.Finish == nil || next.Finish.Outcome != game.Win || s.wins[0] != round {
							t.Fatal("series did not finish at the clinching round")
						}
					} else if next.Finish != nil || next.Window == nil {
						t.Fatal("series ended before it was clinched")
					}
				}
			})
		}
	}
}

func TestPausePreservesDeadlineAndForfeitRetainsScore(t *testing.T) {
	rules := FourInARow()
	ctx, start := opening(t, rules, 3, 30)
	s := start.State
	ctx.Now = ctx.Now.Add(8 * time.Second)
	ctx.Players[1].Connected = false
	pause := rules.OnEvent(ctx, s, game.Event{Kind: game.Disconnected, Player: ctx.Players[1]})
	if pause.Window == nil || pause.Window.Actions || !pause.Window.Deadline.IsZero() || !s.paused {
		t.Fatal("a reserved disconnection must pause live board actions")
	}
	ctx.Now = ctx.Now.Add(5 * time.Second)
	ctx.Players[1].Connected = true
	resume := rules.OnEvent(ctx, s, game.Event{Kind: game.Connected, Player: ctx.Players[1]})
	if !resume.Window.Actions || resume.Window.Deadline.Sub(ctx.Now) != 22*time.Second {
		t.Fatal("reconnect reset the turn budget")
	}

	registry := game.MustRegistry(game.Register(rules))
	match, err := game.NewMatch(registry.Lookup(rules.key), game.MatchSetup{
		ID: "match", RoomID: "room", Now: ctx.Now, Players: ctx.Players,
		Settings: json.RawMessage(`{"bestOf":3,"turnSeconds":10}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	match.Tick(ctx.Now)
	// Expire one turn so the waiting seat leads 1–0, then let that seat depart.
	move := match.View(ctx.Now, "jade").Projection
	var board Board
	if err := json.Unmarshal(move, &board); err != nil {
		t.Fatal(err)
	}
	loser := board.TurnMemberID
	leader := ctx.Players[0].MemberID
	if loser == leader {
		leader = ctx.Players[1].MemberID
	}
	expiry := match.Deadline()
	if err := match.Act(expiry, loser, 1, 1, json.RawMessage(`{"column":0}`)); !errors.Is(err, game.ErrStale) {
		t.Fatalf("move at the exact deadline: %v", err)
	}
	match.Tick(expiry)
	match.Tick(match.Deadline())
	match.PlayerEvent(expiry.Add(3*time.Second), leader, game.Departed)
	result := match.View(expiry, "spectator").Result
	if result == nil || result.Reason != game.Forfeit || len(result.Winners) != 1 || result.Winners[0] != loser {
		t.Fatalf("forfeit winner did not survive the score comparison: %+v", result)
	}
	for _, p := range result.Participants {
		if p.MemberID == leader && (!p.Forfeited || p.Rank != 0 || p.Score != 1) {
			t.Fatal("forfeit rewrote earned series points")
		}
	}
}

package boards

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"ryevo/internal/bot"
)

func encodeBoardAction(action Action) (json.RawMessage, error) { return json.Marshal(action) }

func chooseComputer(t testing.TB, s boardStrategy, view position, level bot.Difficulty, seed uint64, ctx context.Context) int {
	t.Helper()
	plan, ok := bot.Prepare(s, view, level, seed, encodeBoardAction)
	if !ok {
		t.Fatal("could not prepare a playable board")
	}
	var action Action
	if err := json.Unmarshal(plan.Decide(ctx), &action); err != nil {
		t.Fatal(err)
	}
	if (s.gravity && (action.Column == nil || action.Cell != nil)) || (!s.gravity && (action.Cell == nil || action.Column != nil)) {
		t.Fatalf("invalid action type: %+v", action)
	}
	move := s.move(action)
	if s.landing(&view.cells, move) < 0 {
		t.Fatalf("illegal move: %d", move)
	}
	return move
}

func TestBoardComputerTacticsAndLegalMoves(t *testing.T) {
	tic := boardStrategy{TicTacToe()}
	four := boardStrategy{FourInARow()}
	var fourWin, fourBlock, full [42]int
	copy(fourWin[35:], []int{1, 1, 1, 0, 2, 2, 0})
	copy(fourBlock[35:], []int{2, 2, 2, 0, 1, 1, 0})
	for i := range 6 {
		full[i*7+3] = 1 + i%2
	}
	for _, item := range []struct {
		name  string
		rules boardStrategy
		view  position
		want  int
	}{
		{"tic wins", tic, position{[42]int{1, 1, 0, 2, 2, 0}, 1}, 2},
		{"tic blocks", tic, position{[42]int{2, 2, 0, 0, 1, 0, 0, 0, 1}, 1}, 2},
		{"tic draws", tic, position{[42]int{1, 2, 1, 1, 2, 2, 2, 1, 0}, 1}, 8},
		{"four wins", four, position{fourWin, 1}, 3},
		{"four blocks", four, position{fourBlock, 1}, 3},
		{"four skips full column", four, position{full, 1}, -1},
	} {
		t.Run(item.name, func(t *testing.T) {
			for _, level := range bot.Levels() {
				move := chooseComputer(t, item.rules, item.view, level, 23, context.Background())
				if item.want >= 0 && (level != bot.Easy || item.name == "tic draws") && move != item.want {
					t.Errorf("%s chose %d, want %d", level, move, item.want)
				}
				if item.name == "four skips full column" && move == 3 {
					t.Errorf("%s chose the full column", level)
				}
			}
		})
	}
	for _, strategy := range []boardStrategy{tic, four} {
		var moves []int
		for seed := range uint64(24) {
			view, ctx := position{mark: 1}, context.Background()
			move := chooseComputer(t, strategy, view, bot.Easy, seed, ctx)
			if move != chooseComputer(t, strategy, view, bot.Easy, seed, ctx) {
				t.Fatal("same seed produced a different move")
			}
			if !slices.Contains(moves, move) {
				moves = append(moves, move)
			}
		}
		if len(moves) < 3 {
			t.Fatalf("easy should vary its moves by seed: %v", moves)
		}
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if move := chooseComputer(t, four, position{full, 1}, bot.Expert, 99, cancelled); move != 2 {
		t.Fatalf("cancelled expert chose %d, want first legal column 2", move)
	}
}

func TestTicTacToeExpertEveryReachablePosition(t *testing.T) {
	// This oracle uses independent 3x3 win lines and scores only terminal
	// outcomes. A reachable board implies whose turn it is.
	lines := [8][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}
	memo := make(map[[9]int]int)
	strategy := boardStrategy{TicTacToe()}
	var check func([9]int, int) int
	check = func(board [9]int, mark int) int {
		if outcome, ok := memo[board]; ok {
			return outcome
		}
		for _, line := range lines {
			if board[line[0]] != 0 && board[line[0]] == board[line[1]] && board[line[1]] == board[line[2]] {
				return -1
			}
		}
		best := -2
		for i, cell := range board {
			if cell == 0 {
				board[i] = mark
				best = max(best, -check(board, 3-mark))
				board[i] = 0
			}
		}
		if best == -2 {
			return 0
		}
		view := position{mark: mark}
		copy(view.cells[:], board[:])
		move := chooseComputer(t, strategy, view, bot.Expert, 44, context.Background())
		memo[board] = best
		board[move] = mark
		if chosen := -check(board, 3-mark); chosen != best {
			t.Fatalf("expert chose %d for value %d over %d: %v", move, chosen, best, view.cells[:9])
		}
		return best
	}
	if v := check([9]int{}, 1); v != 0 || len(memo) != 4520 {
		t.Fatalf("oracle covered %d playable positions, empty value %d", len(memo), v)
	}
}

func BenchmarkConnectFourComputer(b *testing.B) {
	strategy := boardStrategy{FourInARow()}
	for _, items := range [][]int{nil, {3, 2, 4, 3, 2, 4, 0, 6}, {3, 2, 4, 3, 5, 3, 5, 4, 2, 5}} {
		board := position{mark: 1}
		for _, column := range items {
			board.cells[strategy.landing(&board.cells, column)] = board.mark
			board.mark = 3 - board.mark
		}
		for _, level := range bot.Levels() {
			b.Run(fmt.Sprintf("%d-moves/%s", len(items), level), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					plan, ok := bot.Prepare(strategy, board, level, 19, encodeBoardAction)
					if !ok {
						b.Fatal("missing plan")
					}
					ctx, cancel := context.WithTimeout(context.Background(), plan.Time)
					plan.Decide(ctx)
					cancel()
				}
			})
		}
	}
}

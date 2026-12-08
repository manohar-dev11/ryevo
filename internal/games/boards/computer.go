package boards

import (
	"math/rand/v2"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

type position struct {
	cells [42]int
	mark  int
}

type boardStrategy struct{ Rules }

func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, position]{
		Project: func(_ game.Context, _ Settings, s *state, seat game.Participant, _ bot.Difficulty, _ uint64) (position, bool) {
			if s.paused || s.review != "" || s.roster[s.turn] != seat.MemberID {
				return position{}, false
			}
			return position{cells: s.board, mark: s.turn + 1}, true
		},
		Strategy: boardStrategy{r},
	})
}

func (boardStrategy) Difficulties() []bot.Difficulty { return bot.Levels() }

func (s boardStrategy) Limits(level bot.Difficulty) bot.Limits {
	switch {
	case level == bot.Expert && s.gravity:
		return bot.Limits{Time: 55 * time.Millisecond, Nodes: 18_000}
	case level == bot.Expert:
		return bot.Limits{Time: 40 * time.Millisecond, Nodes: 45_000}
	case level == bot.Hard:
		return bot.Limits{Time: 30 * time.Millisecond, Nodes: 4200}
	default:
		return bot.Limits{Time: 8 * time.Millisecond, Nodes: 64}
	}
}

var squareOrder = [...]int{4, 0, 2, 6, 8, 1, 3, 5, 7}
var columnOrder = [...]int{3, 2, 4, 1, 5, 0, 6}

func (s boardStrategy) order() []int {
	if s.gravity {
		return columnOrder[:]
	}
	return squareOrder[:]
}

func (s boardStrategy) LegalActions(view position) []Action {
	actions := make([]Action, 0, len(s.order()))
	for _, move := range s.order() {
		if s.landing(&view.cells, move) < 0 {
			continue
		}
		if s.gravity {
			actions = append(actions, Action{Column: new(move)})
		} else {
			actions = append(actions, Action{Cell: new(move)})
		}
	}
	return actions
}

func (s boardStrategy) move(action Action) int {
	if s.gravity {
		return *action.Column
	}
	return *action.Cell
}

const winScore = 10_000

func (s boardStrategy) Select(view position, actions []Action, level bot.Difficulty, rng *rand.Rand, budget *bot.Budget) int {
	if level == bot.Easy {
		return rng.IntN(len(actions))
	}
	for _, mark := range [2]int{view.mark, 3 - view.mark} {
		for i, action := range actions {
			cell := s.landing(&view.cells, s.move(action))
			view.cells[cell] = mark
			win := s.won(&view.cells, cell)
			view.cells[cell] = 0
			if win {
				return i
			}
		}
	}
	if level == bot.Medium {
		best, score, ties := 0, -winScore, 0
		for i, action := range actions {
			cell := s.landing(&view.cells, s.move(action))
			view.cells[cell] = view.mark
			value := s.evaluate(&view.cells, view.mark)
			view.cells[cell] = 0
			if value > score {
				best, score, ties = i, value, 1
			} else if value == score {
				ties++
				if rng.IntN(ties) == 0 {
					best = i
				}
			}
		}
		return best
	}

	if level == bot.Hard {
		index, _ := s.search(view, actions, 4, false, budget)
		return index
	}
	if !s.gravity {
		index, _ := s.search(view, actions, len(actions), true, budget)
		return index
	}
	best := 0
	for depth := 2; depth <= 7; depth++ {
		index, complete := s.search(view, actions, depth, true, budget)
		if !complete {
			break
		}
		best = index
	}
	return best
}

func (s boardStrategy) search(view position, actions []Action, depth int, prune bool, budget *bot.Budget) (int, bool) {
	best, score := 0, -2*winScore
	for i, action := range actions {
		value, ok := s.scoreMove(&view.cells, s.landing(&view.cells, s.move(action)), view.mark,
			depth, score, 2*winScore, prune, budget)
		if !ok {
			return best, false
		}
		if value > score {
			best, score = i, value
		}
	}
	return best, true
}

func (s boardStrategy) scoreMove(board *[42]int, cell, mark, depth, alpha, beta int, prune bool, budget *bot.Budget) (int, bool) {
	if !budget.Visit() {
		return 0, false
	}
	board[cell] = mark
	switch {
	case s.won(board, cell):
		board[cell] = 0
		return winScore + depth, true
	case depth == 1:
		score := 0
		for _, move := range s.order() {
			if s.landing(board, move) >= 0 {
				score = s.evaluate(board, mark)
				break
			}
		}
		board[cell] = 0
		return score, true
	default:
		score, ok := s.negamax(board, 3-mark, depth-1, -beta, -alpha, prune, budget)
		board[cell] = 0
		return -score, ok
	}
}

func (s boardStrategy) negamax(board *[42]int, mark, depth, alpha, beta int, prune bool, budget *bot.Budget) (int, bool) {
	best := -2 * winScore
	for _, move := range s.order() {
		cell := s.landing(board, move)
		if cell < 0 {
			continue
		}
		score, ok := s.scoreMove(board, cell, mark, depth, alpha, beta, prune, budget)
		if !ok {
			return 0, false
		}
		best = max(best, score)
		alpha = max(alpha, score)
		if prune && alpha >= beta {
			break
		}
	}
	if best == -2*winScore {
		return 0, true
	}
	return best, true
}

func (s boardStrategy) won(board *[42]int, cell int) bool {
	for _, axis := range axes {
		if 1+s.ray(board, cell, axis.row, axis.column)+s.ray(board, cell, -axis.row, -axis.column) >= s.chain {
			return true
		}
	}
	return false
}

func (s boardStrategy) evaluate(board *[42]int, mark int) int {
	score := 0
	weights := [...]int{0, 1, 7, 48, 0}
	for row := range s.rows {
		for column := range s.columns {
			cell := board[row*s.columns+column]
			if column == s.columns/2 {
				if cell == mark {
					score += 3
				} else if cell != 0 {
					score -= 3
				}
			}
			for _, axis := range axes {
				lastRow := row + (s.chain-1)*axis.row
				lastColumn := column + (s.chain-1)*axis.column
				if lastRow >= s.rows || lastColumn < 0 || lastColumn >= s.columns {
					continue
				}
				var own, opponent int
				for i := range s.chain {
					value := board[(row+i*axis.row)*s.columns+column+i*axis.column]
					if value == mark {
						own++
					} else if value != 0 {
						opponent++
					}
				}
				if opponent == 0 {
					score += weights[own]
				} else if own == 0 {
					score -= weights[opponent]
				}
			}
		}
	}
	return score
}

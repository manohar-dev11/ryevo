// Package boards implements Ryevo's two separately registered board games.
package boards

import (
	"slices"
	"time"

	"ryevo/internal/game"
)

type Rules struct {
	key, name            string
	rows, columns, chain int
	gravity              bool
}

func TicTacToe() Rules  { return Rules{"tic-tac-toe", "Tic-Tac-Toe", 3, 3, 3, false} }
func FourInARow() Rules { return Rules{"connect-four", "Four in a Row", 6, 7, 4, true} }

const reviewTime = 1800 * time.Millisecond

var seriesChoices = []game.IntegerChoice{
	{Value: 1, Label: "Best of 1"}, {Value: 3, Label: "Best of 3"}, {Value: 5, Label: "Best of 5"},
}

var turnChoices = []game.IntegerChoice{
	{Value: 0, Label: "Untimed"}, {Value: 10, Label: "10 seconds"}, {Value: 15, Label: "15 seconds"},
	{Value: 20, Label: "20 seconds"}, {Value: 30, Label: "30 seconds"}, {Value: 45, Label: "45 seconds"},
	{Value: 60, Label: "60 seconds"},
}

type Settings struct {
	BestOf      *int `json:"bestOf"`
	TurnSeconds *int `json:"turnSeconds"`
}

type Action struct {
	Cell   *int `json:"cell,omitempty"`
	Column *int `json:"column,omitempty"`
}

type state struct {
	board          [42]int
	roster         [2]string
	wins           [2]int
	bestOf, round  int
	starter, turn  int
	played, last   int
	winning        []int
	roundWinner    int
	review         string
	turnTime, left time.Duration
	deadline       time.Time
	paused         bool
}

type Board struct {
	Cells        []int  `json:"cells"`
	Round        int    `json:"round"`
	BestOf       int    `json:"bestOf"`
	Wins         [2]int `json:"wins"`
	TurnMemberID string `json:"turnMemberId,omitempty"`
	Played       int    `json:"played"`
	Last         int    `json:"last"`
	Winning      []int  `json:"winning"`
	RoundWinner  int    `json:"roundWinner"`
	Review       string `json:"review,omitempty"`
	Paused       bool   `json:"paused"`
}

type PlayerBoard struct {
	Board
	Mark int `json:"mark"`
}

func (r Rules) Definition() game.Definition {
	return game.Definition{
		Key: r.key, Name: r.name, MinPlayers: 2, MaxPlayers: 2, ViewVersion: 1,
		Options: []game.IntegerOption{
			{Key: "bestOf", Label: "Series length", Min: 1, Max: 5, Default: 1, Choices: seriesChoices},
			{Key: "turnSeconds", Label: "Turn timer", Min: 0, Max: 60, Default: 30, Choices: turnChoices},
		},
	}
}

func (Rules) Settings(settings Settings) (Settings, error) {
	if settings.BestOf == nil {
		settings.BestOf = new(1)
	}
	if settings.TurnSeconds == nil {
		settings.TurnSeconds = new(30)
	}
	if !hasChoice(seriesChoices, *settings.BestOf) || !hasChoice(turnChoices, *settings.TurnSeconds) {
		return Settings{}, game.ErrInput
	}
	return settings, nil
}

func hasChoice(choices []game.IntegerChoice, value int) bool {
	return slices.ContainsFunc(choices, func(choice game.IntegerChoice) bool { return choice.Value == value })
}

func (r Rules) Start(setup game.Setup, settings Settings) (game.Opening[*state], error) {
	s := &state{
		roster:  [2]string{setup.Players[0].MemberID, setup.Players[1].MemberID},
		starter: int(setup.Seed & 1),
		bestOf:  *settings.BestOf, turnTime: time.Duration(*settings.TurnSeconds) * time.Second,
	}
	return game.Opening[*state]{State: s, Window: r.newRound(setup.Context, s)}, nil
}

func (r Rules) newRound(ctx game.Context, s *state) game.Window {
	s.round++
	s.turn = (s.starter + s.round - 1) % 2
	s.board, s.played, s.last, s.winning = [42]int{}, 0, -1, nil
	s.review, s.roundWinner, s.left = "", 0, s.turnTime
	return s.turnWindow(ctx)
}

func (s *state) turnWindow(ctx game.Context) game.Window {
	s.paused = slices.ContainsFunc(ctx.Players, func(p game.Participant) bool { return !p.Connected })
	s.deadline = time.Time{}
	if !s.paused && s.left > 0 {
		s.deadline = ctx.Now.Add(s.left)
	}
	return game.Window{Kind: game.Turn, Deadline: s.deadline, Actions: !s.paused}
}

func (r Rules) position(s *state, action Action) int {
	if !r.gravity {
		if action.Cell == nil || action.Column != nil || *action.Cell < 0 || *action.Cell >= r.rows*r.columns {
			return -1
		}
		return r.landing(&s.board, *action.Cell)
	}
	if action.Column == nil || action.Cell != nil || *action.Column < 0 || *action.Column >= r.columns {
		return -1
	}
	return r.landing(&s.board, *action.Column)
}

func (r Rules) landing(board *[42]int, move int) int {
	if !r.gravity {
		if board[move] == 0 {
			return move
		}
		return -1
	}
	for row := r.rows - 1; row >= 0; row-- {
		if cell := row*r.columns + move; board[cell] == 0 {
			return cell
		}
	}
	return -1
}

func (r Rules) ValidateAction(_ game.Context, s *state, actor game.Participant, action Action) error {
	if s.review != "" || s.paused || s.roster[s.turn] != actor.MemberID || r.position(s, action) < 0 {
		return game.ErrRejected
	}
	return nil
}

func (r Rules) ApplyAction(ctx game.Context, s *state, _ game.Participant, action Action) game.Step[*state] {
	cell := r.position(s, action)
	s.board[cell] = s.turn + 1
	s.last, s.played = cell, s.played+1
	s.winning = r.winningCells(s, cell)
	if len(s.winning) != 0 {
		return s.endRound(ctx, s.turn+1, "win")
	}
	if s.played == r.rows*r.columns {
		return s.endRound(ctx, 0, "draw")
	}
	s.turn = 1 - s.turn
	s.left = s.turnTime
	window := s.turnWindow(ctx)
	return game.Step[*state]{State: s, Window: &window}
}

// Check only lines that cross the newly placed mark.
var axes = [...]struct{ row, column int }{{0, 1}, {1, 0}, {1, 1}, {1, -1}}

func (r Rules) winningCells(s *state, cell int) []int {
	var winning []int
	for _, axis := range axes {
		back := r.ray(&s.board, cell, -axis.row, -axis.column)
		ahead := r.ray(&s.board, cell, axis.row, axis.column)
		if back+ahead+1 >= r.chain {
			if len(winning) == 0 {
				winning = append(winning, cell)
			}
			step := axis.row*r.columns + axis.column
			for i := 1; i <= back; i++ {
				winning = append(winning, cell-i*step)
			}
			for i := 1; i <= ahead; i++ {
				winning = append(winning, cell+i*step)
			}
		}
	}
	return winning
}

func (r Rules) ray(board *[42]int, cell, dr, dc int) int {
	row, column := cell/r.columns, cell%r.columns
	length := 0
	for y, x := row+dr, column+dc; y >= 0 && y < r.rows && x >= 0 && x < r.columns; y, x = y+dr, x+dc {
		if board[y*r.columns+x] != board[cell] {
			break
		}
		length++
	}
	return length
}

func (s *state) endRound(ctx game.Context, winner int, reason string) game.Step[*state] {
	s.review, s.roundWinner = reason, winner
	if winner != 0 {
		s.wins[winner-1]++
	}
	return game.Step[*state]{
		State: s, Window: &game.Window{Kind: game.Intermission, Deadline: ctx.Now.Add(reviewTime)},
	}
}

func (s *state) seriesFinish() *game.Finish {
	if s.wins[0] > s.wins[1]+s.bestOf-s.round || s.wins[1] > s.wins[0]+s.bestOf-s.round {
		return &game.Finish{Outcome: game.Win, Reason: game.Completed}
	}
	if s.round == s.bestOf {
		return &game.Finish{Outcome: game.Draw, Reason: game.Completed}
	}
	return nil
}

func (r Rules) OnEvent(ctx game.Context, s *state, event game.Event) game.Step[*state] {
	switch event.Kind {
	case game.Timeout:
		if event.Timer == game.Turn {
			return s.endRound(ctx, 2-s.turn, "timeout")
		}
		if finish := s.seriesFinish(); finish != nil {
			return game.Step[*state]{State: s, Finish: finish}
		}
		window := r.newRound(ctx, s)
		return game.Step[*state]{State: s, Window: &window}
	case game.Departed:
		if slices.ContainsFunc(ctx.Players, func(p game.Participant) bool { return p.Connected && !p.Forfeited }) {
			return game.Step[*state]{State: s, Finish: &game.Finish{Outcome: game.Win, Reason: game.Forfeit}}
		}
		return game.Step[*state]{State: s, Finish: &game.Finish{Outcome: game.Abandoned, Reason: game.AllPlayersLeft}}
	case game.Connected, game.Disconnected:
		if s.review != "" {
			break
		}
		paused := slices.ContainsFunc(ctx.Players, func(p game.Participant) bool { return !p.Connected })
		if paused == s.paused {
			break
		}
		if paused && !s.deadline.IsZero() {
			s.left = max(time.Nanosecond, s.deadline.Sub(ctx.Now))
		}
		window := s.turnWindow(ctx)
		return game.Step[*state]{State: s, Window: &window}
	}
	return game.Step[*state]{State: s}
}

func (r Rules) SpectatorView(_ game.Context, s *state) Board {
	view := Board{
		Cells: s.board[:r.rows*r.columns], Round: s.round, BestOf: s.bestOf, Wins: s.wins,
		Played: s.played, Last: s.last, Winning: s.winning, RoundWinner: s.roundWinner, Review: s.review, Paused: s.paused,
	}
	if s.review == "" {
		view.TurnMemberID = s.roster[s.turn]
	}
	return view
}

func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) PlayerBoard {
	mark := 1
	if p.MemberID == s.roster[1] {
		mark = 2
	}
	return PlayerBoard{Board: r.SpectatorView(ctx, s), Mark: mark}
}

func (Rules) Results(s *state) game.Scores {
	return game.Scores{Players: map[string]int{s.roster[0]: s.wins[0], s.roster[1]: s.wins[1]}}
}

func (Rules) Cleanup(*state) {}

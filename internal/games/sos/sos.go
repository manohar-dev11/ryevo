package sos

import (
	"slices"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/grid"
)

const maxCells = 100

type Settings struct {
	Size        int `json:"size"`
	Mode        int `json:"mode"`
	Theme       int `json:"theme"`
	TurnSeconds int `json:"turnSeconds"`
	Starter     int `json:"starter"`
}

type Action struct {
	Cell   *int   `json:"cell"`
	Letter string `json:"letter"`
}

type Line struct {
	ID    int `json:"id"`
	From  int `json:"from"`
	To    int `json:"to"`
	Owner int `json:"owner"`
}

type position struct {
	cells           [maxCells]uint8
	size, remaining int
	quick, won      bool
	eligible        [4]bool
	seat            int
}

type state struct {
	position
	turn  grid.Turn
	ids   []string
	theme int
	lines []Line
	last  int
}

type View struct {
	Size      int    `json:"size"`
	Quick     bool   `json:"quick"`
	Notebook  bool   `json:"notebook"`
	Cells     []int  `json:"cells"`
	Scores    [4]int `json:"scores"`
	Lines     []Line `json:"lines"`
	Turn      string `json:"turn"`
	Last      int    `json:"last"`
	Remaining int    `json:"remaining"`
	Playable  bool   `json:"playable,omitempty"`
}

type Rules struct{}

var sizes = []int{3, 5, 6, 8, 10}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "sos", Name: "SOS", MinPlayers: 2, MaxPlayers: 4, ViewVersion: 1, AllowActiveSpectating: true,
		Options: append([]game.IntegerOption{
			{Key: "size", Label: "Board size", Min: 3, Max: 10, Default: 5, Choices: []game.IntegerChoice{
				{Value: 3, Label: "3 × 3"}, {Value: 5, Label: "5 × 5"}, {Value: 6, Label: "6 × 6"}, {Value: 8, Label: "8 × 8"}, {Value: 10, Label: "10 × 10"},
			}},
			{Key: "mode", Label: "Rules", Min: 0, Max: 1, Default: 0, Choices: []game.IntegerChoice{{Value: 0, Label: "Classic · most lines wins"}, {Value: 1, Label: "Quick · first line wins"}}},
			{Key: "theme", Label: "Board style", Min: 0, Max: 1, Default: 0, Choices: []game.IntegerChoice{{Value: 0, Label: "Graph paper"}, {Value: 1, Label: "Modern Ryevo"}}},
		}, grid.Options()...),
	}
}

func (Rules) Settings(c Settings) (Settings, error) {
	if c.Size == 0 {
		c.Size = 5
	}
	if !slices.Contains(sizes, c.Size) || c.Mode < 0 || c.Mode > 1 || c.Theme < 0 || c.Theme > 1 || !grid.ValidSettings(c.TurnSeconds, c.Starter) {
		return c, game.ErrInput
	}
	return c, nil
}

func (Rules) Start(setup game.Setup, c Settings) (game.Opening[*state], error) {
	turn, ids := grid.Begin(setup, c.TurnSeconds, c.Starter)
	s := &state{position: position{size: c.Size, remaining: c.Size * c.Size, quick: c.Mode == 1}, turn: turn, ids: ids, theme: c.Theme, lines: []Line{}, last: -1}
	return game.Opening[*state]{State: s, Window: *turn.Window(setup.Now), Duration: time.Hour}, nil
}

func (Rules) ValidateAction(ctx game.Context, s *state, p game.Participant, a Action) error {
	if !grid.Playing(ctx, p, s.turn) || a.Cell == nil || *a.Cell < 0 || *a.Cell >= s.size*s.size ||
		s.cells[*a.Cell] != 0 || (a.Letter != "S" && a.Letter != "O") {
		return game.ErrRejected
	}
	return nil
}

func (Rules) ApplyAction(ctx game.Context, s *state, _ game.Participant, a Action) game.Step[*state] {
	at := *a.Cell
	mark := uint8(1)
	if a.Letter == "O" {
		mark = 2
	}
	s.cells[at], s.last = mark, at
	s.remaining--
	points, _ := s.linesAt(at, func(from, to int) {
		s.lines = append(s.lines, Line{From: from, To: to, ID: from*maxCells + to, Owner: s.turn.Seat + 1})
	})
	s.turn.Scores[s.turn.Seat] += points
	if (points > 0 && s.quick) || s.remaining == 0 {
		return game.Step[*state]{State: s, Finish: s.turn.Finish(ctx.Players, game.Completed)}
	}
	if points == 0 {
		s.turn.Advance(ctx.Players)
	}
	return game.Step[*state]{State: s, Window: s.turn.Window(ctx.Now)}
}

func (Rules) OnEvent(ctx game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.Timeout && e.Timer == game.MatchLimit {
		return game.Step[*state]{State: s, Finish: s.turn.Finish(ctx.Players, game.LimitReached)}
	}
	w, f := s.turn.Event(ctx, e)
	return game.Step[*state]{State: s, Window: w, Finish: f}
}

func (Rules) SpectatorView(_ game.Context, s *state) View {
	cells := make([]int, s.size*s.size)
	for i := range cells {
		cells[i] = int(s.cells[i])
	}
	return View{Size: s.size, Quick: s.quick, Notebook: s.theme == 0, Cells: cells, Scores: s.turn.Scores,
		Lines: s.lines, Turn: s.ids[s.turn.Seat], Last: s.last, Remaining: s.remaining}
}

func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) View {
	view := r.SpectatorView(ctx, s)
	view.Playable = grid.Playing(ctx, p, s.turn)
	return view
}

func (Rules) Results(s *state) game.Scores { return s.turn.ScoresFor(s.ids) }
func (Rules) Cleanup(*state)               {}

// Enumerate only lines through the changed square. A line completes once
// because a square can only change from empty to occupied.
func (p *position) linesAt(at int, completed func(int, int)) (points, threats int) {
	row, col := at/p.size, at%p.size
	want := [3]uint8{1, 2, 1}
	for _, d := range [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
		for offset := range 3 {
			startRow, startCol := row-offset*d[0], col-offset*d[1]
			endRow, endCol := startRow+2*d[0], startCol+2*d[1]
			if min(startRow, startCol, endRow, endCol) < 0 || max(startRow, startCol, endRow, endCol) >= p.size {
				continue
			}
			from, to := startRow*p.size+startCol, endRow*p.size+endCol
			values := [3]uint8{p.cells[from], p.cells[(from+to)/2], p.cells[to]}
			empty, correct := 0, 0
			for i, v := range values {
				if v == 0 {
					empty++
				} else if v == want[i] {
					correct++
				}
			}
			if correct == 3 {
				points++
				if completed != nil {
					completed(from, to)
				}
			} else if correct == 2 && empty == 1 {
				threats++
			}
		}
	}
	return points, threats
}

func (Rules) Registration() game.Registration {
	return game.RegisterWithComputer(Rules{}, game.ComputerAdapter[Settings, *state, Action, position]{
		Project: func(ctx game.Context, _ Settings, s *state, seat game.Participant, _ bot.Difficulty, _ uint64) (position, bool) {
			p := s.position
			p.eligible, p.seat = grid.Eligible(ctx.Players), s.turn.Seat
			return p, grid.Playing(ctx, seat, s.turn)
		}, Strategy: strategy{},
	})
}

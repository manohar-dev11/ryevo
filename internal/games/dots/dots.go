package dots

import (
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/grid"
)

const maxDimension = 7

type Settings struct {
	Width       int `json:"width"`
	Height      int `json:"height"`
	TurnSeconds int `json:"turnSeconds"`
	Starter     int `json:"starter"`
}
type Action struct {
	Edge *int `json:"edge"`
}

type position struct {
	width, height, remaining int
	edges                    [2 * maxDimension * (maxDimension + 1)]uint8
	sides                    [maxDimension * maxDimension]uint8
	eligible                 [4]bool
	seat                     int
}

type state struct {
	position
	turn      grid.Turn
	ids       []string
	owners    [maxDimension * maxDimension]uint8
	boxesLeft int
	last      int
}

type View struct {
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Edges     []int  `json:"edges"`
	Boxes     []int  `json:"boxes"`
	Scores    [4]int `json:"scores"`
	Turn      string `json:"turn"`
	Remaining int    `json:"remaining"`
	EdgesLeft int    `json:"edgesLeft"`
	Last      int    `json:"last"`
	Playable  bool   `json:"playable,omitempty"`
}

type Rules struct{}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "dots-and-boxes", Name: "Dots and Boxes", MinPlayers: 2, MaxPlayers: 4, ViewVersion: 1, AllowActiveSpectating: true,
		Options: append([]game.IntegerOption{
			{Key: "width", Label: "Columns of boxes", Min: 2, Max: maxDimension, Default: 4},
			{Key: "height", Label: "Rows of boxes", Min: 2, Max: maxDimension, Default: 4},
		}, grid.Options()...),
	}
}

func (Rules) Settings(c Settings) (Settings, error) {
	if c.Width == 0 {
		c.Width = 4
	}
	if c.Height == 0 {
		c.Height = 4
	}
	if min(c.Width, c.Height) < 2 || max(c.Width, c.Height) > maxDimension || !grid.ValidSettings(c.TurnSeconds, c.Starter) {
		return c, game.ErrInput
	}
	return c, nil
}

func (Rules) Start(setup game.Setup, c Settings) (game.Opening[*state], error) {
	turn, ids := grid.Begin(setup, c.TurnSeconds, c.Starter)
	p := position{width: c.Width, height: c.Height}
	p.remaining = p.edgeCount()
	s := &state{position: p, turn: turn, ids: ids, boxesLeft: c.Width * c.Height, last: -1}
	return game.Opening[*state]{State: s, Window: *turn.Window(setup.Now), Duration: time.Hour}, nil
}

func (p position) horizontal() int { return p.width * (p.height + 1) }
func (p position) edgeCount() int  { return p.horizontal() + (p.width+1)*p.height }

// Edges are row-major horizontal edges followed by row-major vertical ones.
func (p *position) adjacent(edge int) (boxes [2]int, count int) {
	if edge < p.horizontal() {
		row, col := edge/p.width, edge%p.width
		if row > 0 {
			boxes[count] = (row-1)*p.width + col
			count++
		}
		if row < p.height {
			boxes[count] = row*p.width + col
			count++
		}
	} else {
		row, col := (edge-p.horizontal())/(p.width+1), (edge-p.horizontal())%(p.width+1)
		if col > 0 {
			boxes[count] = row*p.width + col - 1
			count++
		}
		if col < p.width {
			boxes[count] = row*p.width + col
			count++
		}
	}
	return boxes, count
}

func (p *position) take(edge int, owner uint8) (claimed [2]int, points, threats int) {
	p.edges[edge] = owner
	p.remaining--
	boxes, count := p.adjacent(edge)
	for _, box := range boxes[:count] {
		p.sides[box]++
		switch p.sides[box] {
		case 3:
			threats++
		case 4:
			claimed[points] = box
			points++
		}
	}
	return claimed, points, threats
}

func (Rules) ValidateAction(ctx game.Context, s *state, p game.Participant, a Action) error {
	if !grid.Playing(ctx, p, s.turn) || a.Edge == nil || *a.Edge < 0 || *a.Edge >= s.edgeCount() || s.edges[*a.Edge] != 0 {
		return game.ErrRejected
	}
	return nil
}

func (Rules) ApplyAction(ctx game.Context, s *state, _ game.Participant, a Action) game.Step[*state] {
	s.last = *a.Edge
	owner := uint8(s.turn.Seat + 1)
	claimed, points, _ := s.take(s.last, owner)
	for _, box := range claimed[:points] {
		s.owners[box] = owner
	}
	s.turn.Scores[s.turn.Seat] += points
	s.boxesLeft -= points
	if s.boxesLeft == 0 {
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
	edges, boxes := make([]int, s.edgeCount()), make([]int, s.width*s.height)
	for i := range edges {
		edges[i] = int(s.edges[i])
	}
	for i := range boxes {
		boxes[i] = int(s.owners[i])
	}
	return View{Width: s.width, Height: s.height, Edges: edges, Boxes: boxes, Scores: s.turn.Scores, Turn: s.ids[s.turn.Seat],
		Remaining: s.boxesLeft, EdgesLeft: s.remaining, Last: s.last}
}

func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) View {
	v := r.SpectatorView(ctx, s)
	v.Playable = grid.Playing(ctx, p, s.turn)
	return v
}

func (Rules) Results(s *state) game.Scores { return s.turn.ScoresFor(s.ids) }
func (Rules) Cleanup(*state)               {}

func (Rules) Registration() game.Registration {
	return game.RegisterWithComputer(Rules{}, game.ComputerAdapter[Settings, *state, Action, position]{
		Project: func(ctx game.Context, _ Settings, s *state, p game.Participant, _ bot.Difficulty, _ uint64) (position, bool) {
			view := s.position
			view.eligible, view.seat = grid.Eligible(ctx.Players), s.turn.Seat
			return view, grid.Playing(ctx, p, s.turn)
		}, Strategy: strategy{},
	})
}

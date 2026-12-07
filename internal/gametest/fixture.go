// Package gametest contains private engine fixtures. Only tests may register them.
package gametest

import (
	"errors"
	"slices"
	"sync/atomic"
	"time"

	"ryevo/internal/game"
)

const Relay = "engine-relay"
const Duel = "engine-duel"

type Rules struct {
	Duel    bool
	Cleaned *atomic.Int32
}

func Registry() *game.Registry {
	return game.MustRegistry(Registrations()...)
}

func Registrations() []game.Registration {
	return []game.Registration{game.Register(Rules{}), game.Register(Rules{Duel: true})}
}

type Settings struct {
	TurnSeconds *int `json:"turnSeconds"`
}

type Action struct {
	Choice int `json:"choice"`
}

type state struct {
	stage       game.TimerKind
	duration    time.Duration
	order       []string
	turn        int
	points      map[string]int
	submissions map[string]int
	cards       map[string]string
	answer      int
}

type publicView struct {
	Stage         game.TimerKind `json:"stage"`
	TurnMemberID  string         `json:"turnMemberId,omitempty"`
	Submissions   int            `json:"submissions"`
	CorrectAnswer int            `json:"correctAnswer,omitempty"`
}

type playerView struct {
	publicView
	PrivateCard string `json:"privateCard,omitempty"`
	Choice      int    `json:"choice,omitempty"`
}

func (r Rules) Definition() game.Definition {
	d := game.Definition{
		Key: Relay, Name: "Engine relay", MinPlayers: 2, MaxPlayers: 4, ViewVersion: 1,
		AllowActiveSpectating: true,
		Options:               []game.IntegerOption{{Key: "turnSeconds", Label: "Action window in seconds", Min: 1, Max: 30, Default: 12}},
	}
	if r.Duel {
		d.Key, d.Name, d.MaxPlayers, d.AllowActiveSpectating = Duel, "Engine duel", 2, false
	}
	return d
}

func (Rules) Settings(c Settings) (Settings, error) {
	if c.TurnSeconds == nil {
		c.TurnSeconds = new(12)
	}
	if *c.TurnSeconds < 1 || *c.TurnSeconds > 30 {
		return Settings{}, errors.New("fixture window outside its permitted range")
	}
	return c, nil
}

func (r Rules) Start(ctx game.Setup, c Settings) (game.Opening[*state], error) {
	s := &state{
		stage: game.Turn, duration: time.Duration(*c.TurnSeconds) * time.Second, answer: 3,
		points: make(map[string]int), submissions: make(map[string]int), cards: make(map[string]string),
	}
	for _, p := range ctx.Players {
		s.order = append(s.order, p.MemberID)
		if !r.Duel {
			// Use a long, unbroken identifier to exercise mobile text reflow.
			s.cards[p.MemberID] = "private-card-" + p.MemberID + p.MemberID
		}
	}
	if r.Duel && ctx.Rematch {
		slices.Reverse(s.order)
	}
	return game.Opening[*state]{State: s, Window: r.turnWindow(ctx.Context, s), Duration: 90 * time.Second}, nil
}

func (Rules) ValidateAction(_ game.Context, s *state, p game.Participant, a Action) error {
	if a.Choice < 1 || a.Choice > 3 ||
		(s.stage == game.Turn && s.order[s.turn] != p.MemberID) ||
		(s.stage == game.Round && s.submissions[p.MemberID] != 0) {
		return errors.New("fixture choice unavailable")
	}
	return nil
}

func (r Rules) ApplyAction(ctx game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	if s.stage == game.Turn {
		s.points[p.MemberID] += a.Choice
		return r.nextTurn(ctx, s)
	}
	s.submissions[p.MemberID] = a.Choice
	if allSubmitted(ctx, s) {
		return reveal(ctx, s)
	}
	return game.Step[*state]{State: s}
}

func (r Rules) OnEvent(ctx game.Context, s *state, event game.Event) game.Step[*state] {
	switch event.Kind {
	case game.Timeout:
		switch event.Timer {
		case game.Turn:
			return r.nextTurn(ctx, s)
		case game.Round:
			return reveal(ctx, s)
		case game.Intermission:
			return finish(s, game.Scored, game.Completed)
		case game.MatchLimit:
			return finish(s, game.Scored, game.LimitReached)
		}
	case game.Connected, game.Disconnected:
		if r.Duel {
			window := r.turnWindow(ctx, s)
			return game.Step[*state]{State: s, Window: &window}
		}
	case game.Departed:
		if r.Duel {
			for _, p := range ctx.Players {
				if p.Connected && !p.Forfeited {
					s.points[p.MemberID] = max(s.points[s.order[0]], s.points[s.order[1]]) + 1
					return finish(s, game.Win, game.Forfeit)
				}
			}
			return finish(s, game.Abandoned, game.AllPlayersLeft)
		}
		if s.stage == game.Turn && s.order[s.turn] == event.Player.MemberID {
			return r.nextTurn(ctx, s)
		}
		if s.stage == game.Round && allSubmitted(ctx, s) {
			return reveal(ctx, s)
		}
	}
	return game.Step[*state]{State: s}
}

func (r Rules) turnWindow(ctx game.Context, s *state) game.Window {
	if r.Duel && slices.ContainsFunc(ctx.Players, func(p game.Participant) bool { return !p.Connected }) {
		return game.Window{Kind: game.Turn}
	}
	return game.Window{Kind: game.Turn, Deadline: ctx.Now.Add(s.duration), Actions: true}
}

func (r Rules) nextTurn(ctx game.Context, s *state) game.Step[*state] {
	if !r.Duel {
		s.stage = game.Round
		return game.Step[*state]{State: s, Window: &game.Window{Kind: game.Round, Deadline: ctx.Now.Add(s.duration), Actions: true}}
	}
	if s.turn == 0 {
		s.turn++
		window := r.turnWindow(ctx, s)
		return game.Step[*state]{State: s, Window: &window}
	}
	outcome := game.Win
	if s.points[s.order[0]] == s.points[s.order[1]] {
		outcome = game.Draw
	}
	return finish(s, outcome, game.Completed)
}

func allSubmitted(ctx game.Context, s *state) bool {
	return !slices.ContainsFunc(ctx.Players, func(p game.Participant) bool {
		return !p.Forfeited && s.submissions[p.MemberID] == 0
	})
}

func reveal(ctx game.Context, s *state) game.Step[*state] {
	s.stage = game.Intermission
	for id, choice := range s.submissions {
		if choice == s.answer {
			s.points[id] += 2
		}
	}
	return game.Step[*state]{State: s, Window: &game.Window{Kind: game.Intermission, Deadline: ctx.Now.Add(2 * time.Second)}}
}

func finish(s *state, outcome game.Outcome, reason game.Reason) game.Step[*state] {
	return game.Step[*state]{State: s, Finish: &game.Finish{Outcome: outcome, Reason: reason}}
}

func (Rules) SpectatorView(_ game.Context, s *state) publicView {
	view := publicView{Stage: s.stage, Submissions: len(s.submissions)}
	if s.stage == game.Turn {
		view.TurnMemberID = s.order[s.turn]
	}
	if s.stage == game.Intermission {
		view.CorrectAnswer = s.answer
	}
	return view
}

func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) playerView {
	return playerView{r.SpectatorView(ctx, s), s.cards[p.MemberID], s.submissions[p.MemberID]}
}

func (r Rules) Results(s *state) game.Scores {
	score := game.Scores{Players: s.points}
	if r.Duel {
		return score
	}
	score.Teams = []game.TeamScore{{ID: 1}, {ID: 2}}
	for i, id := range s.order {
		team := &score.Teams[i%2]
		team.Members = append(team.Members, id)
		team.Points += s.points[id]
	}
	return score
}

func (r Rules) Cleanup(*state) {
	if r.Cleaned != nil {
		r.Cleaned.Add(1)
	}
}

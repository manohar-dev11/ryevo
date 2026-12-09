package rps

import (
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

type Settings struct {
	BestOf        int `json:"bestOf"`
	ChoiceSeconds int `json:"choiceSeconds"`
	RevealMS      int `json:"revealMs"`
}
type Choice string

const (
	Rock     Choice = "rock"
	Paper    Choice = "paper"
	Scissors Choice = "scissors"
)

var choices = [...]Choice{Rock, Paper, Scissors}

type Action struct {
	Choice Choice `json:"choice"`
}
type Round struct {
	Choices [2]Choice `json:"choices"`
	Winner  int       `json:"winner"`
}
type state struct {
	config    Settings
	ids       [2]string
	choices   [2]Choice
	history   [7]Round
	completed int
	scores    [2]int
	revealing bool
}
type View struct {
	Round     int     `json:"round"`
	BestOf    int     `json:"bestOf"`
	Scores    [2]int  `json:"scores"`
	Ready     [2]bool `json:"ready"`
	Reveal    *Round  `json:"reveal,omitempty"`
	OwnChoice Choice  `json:"ownChoice,omitempty"`
	Playable  bool    `json:"playable,omitempty"`
}
type Rules struct{}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "rock-paper-scissors", Name: "Rock Paper Scissors", MinPlayers: 2, MaxPlayers: 2, ViewVersion: 1, AllowActiveSpectating: true,
		Options: []game.IntegerOption{
			{Key: "bestOf", Label: "Series length", Min: 1, Max: 7, Default: 3, Choices: []game.IntegerChoice{
				{Value: 1, Label: "Best of 1"}, {Value: 3, Label: "Best of 3"}, {Value: 5, Label: "Best of 5"}, {Value: 7, Label: "Best of 7"},
			}},
			{Key: "choiceSeconds", Label: "Choice deadline (seconds)", Min: 5, Max: 60, Default: 15},
			{Key: "revealMs", Label: "Reveal duration (milliseconds)", Min: 500, Max: 5000, Default: 1200},
		},
	}
}
func (Rules) Settings(c Settings) (Settings, error) {
	if c.BestOf == 0 {
		c.BestOf = 3
	}
	if c.ChoiceSeconds == 0 {
		c.ChoiceSeconds = 15
	}
	if c.RevealMS == 0 {
		c.RevealMS = 1200
	}
	if c.BestOf < 1 || c.BestOf > 7 || c.BestOf%2 == 0 || c.ChoiceSeconds < 5 || c.ChoiceSeconds > 60 || c.RevealMS < 500 || c.RevealMS > 5000 {
		return c, game.ErrInput
	}
	return c, nil
}
func (s *state) window(now time.Time) *game.Window {
	return &game.Window{Kind: game.Round, Deadline: now.Add(time.Duration(s.config.ChoiceSeconds) * time.Second), Actions: true}
}
func (Rules) Start(setup game.Setup, c Settings) (game.Opening[*state], error) {
	s := &state{config: c, ids: [2]string{setup.Players[0].MemberID, setup.Players[1].MemberID}}
	return game.Opening[*state]{State: s, Window: *s.window(setup.Now)}, nil
}
func (s *state) seat(id string) int {
	if id == s.ids[0] {
		return 0
	}
	if id == s.ids[1] {
		return 1
	}
	return -1
}
func index(c Choice) int {
	for i, v := range choices {
		if c == v {
			return i
		}
	}
	return -1
}

// Winner is a one-based seat number. Zero is a tie, including two timeouts.
func winner(a, b Choice) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 2
	case b == "" || (index(a)+2)%len(choices) == index(b):
		return 1
	default:
		return 2
	}
}

func (Rules) ValidateAction(_ game.Context, s *state, p game.Participant, a Action) error {
	i := s.seat(p.MemberID)
	if i < 0 || s.revealing || s.choices[i] != "" || index(a.Choice) < 0 {
		return game.ErrRejected
	}
	return nil
}
func (Rules) ApplyAction(ctx game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	s.choices[s.seat(p.MemberID)] = a.Choice
	if s.choices[0] != "" && s.choices[1] != "" {
		return s.reveal(ctx.Now)
	}
	return game.Step[*state]{State: s}
}
func (s *state) reveal(now time.Time) game.Step[*state] {
	won := winner(s.choices[0], s.choices[1])
	s.history[s.completed] = Round{Choices: s.choices, Winner: won}
	s.completed++
	if won != 0 {
		s.scores[won-1]++
	}
	s.revealing = true
	return game.Step[*state]{State: s, Window: &game.Window{Kind: game.Reveal,
		Deadline: now.Add(time.Duration(s.config.RevealMS) * time.Millisecond)}}
}
func (Rules) OnEvent(ctx game.Context, s *state, e game.Event) game.Step[*state] {
	step := game.Step[*state]{State: s}
	if e.Kind == game.Departed {
		step.Finish = &game.Finish{Outcome: game.Win, Reason: game.Forfeit}
		return step
	}
	if e.Kind != game.Timeout {
		return step
	}
	if e.Timer == game.Round {
		return s.reveal(ctx.Now)
	}
	if e.Timer == game.Reveal {
		left := s.config.BestOf - s.completed
		lead := max(s.scores[0], s.scores[1]) - min(s.scores[0], s.scores[1])
		if left == 0 || lead > left {
			outcome := game.Win
			if lead == 0 {
				outcome = game.Draw
			}
			step.Finish = &game.Finish{Outcome: outcome, Reason: game.Completed}
		} else {
			s.choices = [2]Choice{}
			s.revealing = false
			step.Window = s.window(ctx.Now)
		}
	}
	return step
}

func (Rules) SpectatorView(_ game.Context, s *state) View {
	view := View{Round: s.completed + 1, BestOf: s.config.BestOf, Scores: s.scores,
		Ready: [2]bool{s.choices[0] != "", s.choices[1] != ""}}
	if s.revealing {
		view.Round = s.completed
		view.Reveal = &s.history[s.completed-1]
	}
	return view
}
func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) View {
	v := r.SpectatorView(ctx, s)
	if i := s.seat(p.MemberID); i >= 0 && !s.revealing {
		v.OwnChoice = s.choices[i]
		v.Playable = v.OwnChoice == ""
	}
	return v
}
func (Rules) Results(s *state) game.Scores {
	return game.Scores{Players: map[string]int{s.ids[0]: s.scores[0], s.ids[1]: s.scores[1]}}
}
func (Rules) Cleanup(*state) {}

func (Rules) Registration() game.Registration {
	return game.RegisterWithComputer(Rules{}, game.ComputerAdapter[Settings, *state, Action, history]{
		Project: func(_ game.Context, _ Settings, s *state, p game.Participant, _ bot.Difficulty, _ uint64) (history, bool) {
			seat := s.seat(p.MemberID)
			if seat < 0 || s.revealing || s.choices[seat] != "" {
				return history{}, false
			}
			var view history
			view.count = s.completed
			for i, round := range s.history[:s.completed] {
				view.opponent[i] = round.Choices[1-seat]
			}
			return view, true
		}, Strategy: strategy{},
	})
}

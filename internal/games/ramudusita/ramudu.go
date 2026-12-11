// Package ramudusita implements the Telugu paper-chit game.
package ramudusita

import (
	"math/rand/v2"
	"slices"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
)

type Role int

const (
	Ramudu Role = iota + 1
	Sita
	Lakshmanudu
	Hanumanthudu
	Bharathudu
	Sugrivudu
)

var roles = [...]Role{Ramudu, Sita, Lakshmanudu, Hanumanthudu, Bharathudu, Sugrivudu}
var roleNames = [...]string{"Ramudu", "Sita", "Lakshmanudu", "Hanumanthudu", "Bharathudu", "Sugrivudu"}
var traditionalPoints = [...]int{1000, 1000, 900, 800, 700, 600}
var limits = [...]int{5, 10, 20, 5000, 10000, 20000}

type Settings struct {
	Format            int  `json:"format"`
	Language          int  `json:"language"`
	GuessSeconds      int  `json:"guessSeconds"`
	RevealMS          int  `json:"revealMs"`
	DiscussionSeconds int  `json:"discussionSeconds"`
	Ramudu            *int `json:"ramuduPoints"`
	Sita              *int `json:"sitaPoints"`
	Lakshmanudu       *int `json:"lakshmanuduPoints"`
	Hanumanthudu      *int `json:"hanumanthuduPoints"`
	Bharathudu        *int `json:"bharathuduPoints"`
	Sugrivudu         *int `json:"sugrivuduPoints"`
}

type Action struct {
	Claim Role   `json:"claim,omitempty"`
	Open  bool   `json:"open,omitempty"`
	Guess string `json:"guess,omitempty"`
}

type Round struct {
	Number  int    `json:"number"`
	Roles   []Role `json:"roles"`
	Points  []int  `json:"points"`
	Guess   string `json:"guess,omitempty"`
	Correct bool   `json:"correct"`
}

type View struct {
	Phase    string   `json:"phase"`
	Language int      `json:"language"`
	Round    int      `json:"round"`
	Scores   []int    `json:"scores"`
	History  []Round  `json:"history"`
	Winners  []string `json:"winners,omitempty"`
	OwnRole  Role     `json:"ownRole,omitempty"`
	Claims   []Role   `json:"claims,omitempty"`
	Ramudu   string   `json:"ramudu,omitempty"`
}

type state struct {
	session.Roster
	config  Settings
	deck    []Role
	opened  []bool
	claims  []Role
	phase   string
	random  *rand.Rand
	history []Round
}

type Rules struct{}

func (Rules) Definition() game.Definition {
	options := []game.IntegerOption{
		session.Choice("format", "Match format", "5 rounds", "10 rounds", "20 rounds", "First to 5,000", "First to 10,000", "First to 20,000"),
		session.Choice("language", "Notebook language", "English", "తెలుగు", "Bilingual"),
		{Key: "guessSeconds", Label: "Guess time (seconds)", Min: 5, Max: 90, Default: 20},
		{Key: "revealMs", Label: "Reveal time (milliseconds)", Min: 500, Max: 8000, Default: 2500},
		{Key: "discussionSeconds", Label: "Discussion time (seconds, 0 off)", Min: 0, Max: 45},
	}
	keys := []string{"ramuduPoints", "sitaPoints", "lakshmanuduPoints", "hanumanthuduPoints", "bharathuduPoints", "sugrivuduPoints"}
	for i, key := range keys {
		options = append(options, game.IntegerOption{Key: key, Label: roleNames[i] + " points", Min: 0, Max: 2000, Default: traditionalPoints[i]})
	}
	return game.Definition{Key: "ramudu-sita", Name: "Ramudu Sita", MinPlayers: 5, MaxPlayers: 6, ViewVersion: 1, AllowActiveSpectating: true, Options: options}
}

func (s *Settings) points() [6]**int {
	return [6]**int{&s.Ramudu, &s.Sita, &s.Lakshmanudu, &s.Hanumanthudu, &s.Bharathudu, &s.Sugrivudu}
}

func (Rules) Settings(s Settings) (Settings, error) {
	if s.GuessSeconds == 0 {
		s.GuessSeconds = 20
	}
	if s.RevealMS == 0 {
		s.RevealMS = 2500
	}
	if s.Format < 0 || s.Format >= len(limits) || s.Language < 0 || s.Language > 2 ||
		s.GuessSeconds < 5 || s.GuessSeconds > 90 || s.RevealMS < 500 || s.RevealMS > 8000 || s.DiscussionSeconds < 0 || s.DiscussionSeconds > 45 {
		return s, game.ErrInput
	}
	for i, score := range s.points() {
		if *score == nil {
			*score = new(traditionalPoints[i])
		}
		if **score < 0 || **score > 2000 {
			return s, game.ErrInput
		}
	}
	return s, nil
}

func (r Rules) Start(setup game.Setup, c Settings) (game.Opening[*state], error) {
	n := len(setup.Players)
	if n < 5 || n > len(roles) {
		return game.Opening[*state]{}, game.ErrInput
	}
	s := &state{Roster: session.New(setup), config: c, deck: slices.Clone(roles[:n]), opened: make([]bool, n),
		claims: make([]Role, n), random: bot.Random(setup.Seed), history: []Round{}}
	return game.Opening[*state]{State: s, Window: *s.deal(setup.Now), Duration: 2 * time.Hour}, nil
}

func (s *state) deal(now time.Time) *game.Window {
	s.random.Shuffle(len(s.deck), func(i, j int) { s.deck[i], s.deck[j] = s.deck[j], s.deck[i] })
	clear(s.opened)
	clear(s.claims)
	s.phase = "chits"
	return &game.Window{Kind: game.Round, Deadline: now.Add(4 * time.Second), Actions: true}
}

func (s *state) guessWindow(now time.Time) *game.Window {
	s.phase = "guess"
	return &game.Window{Kind: game.Round, Deadline: now.Add(time.Duration(s.config.GuessSeconds) * time.Second), Actions: true}
}

func (Rules) ValidateAction(ctx game.Context, s *state, p game.Participant, a Action) error {
	i := slices.Index(s.IDs, p.MemberID)
	if i < 0 || !p.Connected || p.Forfeited {
		return game.ErrRejected
	}
	if a.Claim != 0 {
		if !a.Open && a.Guess == "" && s.phase == "discussion" && a.Claim >= Ramudu && int(a.Claim) <= len(s.deck) && s.claims[i] == 0 {
			return nil
		}
		return game.ErrRejected
	}
	if a.Open && a.Guess == "" && (s.phase == "chits" || s.phase == "discussion" || s.phase == "guess") && !s.opened[i] {
		return nil
	}
	target := slices.Index(s.IDs, a.Guess)
	if !a.Open && s.phase == "guess" && s.deck[i] == Ramudu && target >= 0 && target != i && !ctx.Players[target].Forfeited {
		return nil
	}
	return game.ErrRejected
}

func (Rules) ApplyAction(ctx game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	if a.Open {
		s.opened[slices.Index(s.IDs, p.MemberID)] = true
		return game.Step[*state]{State: s}
	}
	if a.Claim != 0 {
		s.claims[slices.Index(s.IDs, p.MemberID)] = a.Claim
		return game.Step[*state]{State: s}
	}
	return s.reveal(ctx.Now, a.Guess)
}

func (s *state) reveal(now time.Time, guess string) game.Step[*state] {
	correct := guess == s.IDs[slices.Index(s.deck, Sita)]
	round := Round{Number: len(s.history) + 1, Roles: slices.Clone(s.deck), Points: make([]int, len(s.deck)), Guess: guess, Correct: correct}
	scores := s.config.points()
	for i, role := range s.deck {
		if role == Ramudu && !correct || role == Sita && correct {
			continue
		}
		round.Points[i] = **scores[role-1]
		s.Points[i] += round.Points[i]
	}
	s.history = append(s.history, round)
	s.phase = "reveal"
	return game.Step[*state]{State: s, Window: &game.Window{Kind: game.Reveal, Deadline: now.Add(time.Duration(s.config.RevealMS) * time.Millisecond)}}
}

func (Rules) OnEvent(ctx game.Context, s *state, e game.Event) game.Step[*state] {
	step := game.Step[*state]{State: s}
	if e.Kind == game.Departed {
		step.Finish = &game.Finish{Outcome: game.Abandoned, Reason: game.RosterChanged}
		return step
	}
	if e.Kind != game.Timeout {
		return step
	}
	if e.Timer == game.MatchLimit {
		step.Finish = session.Finish(game.LimitReached)
		return step
	}
	switch s.phase {
	case "chits":
		if s.config.DiscussionSeconds > 0 {
			s.phase = "discussion"
			step.Window = &game.Window{Kind: game.Intermission, Deadline: ctx.Now.Add(time.Duration(s.config.DiscussionSeconds) * time.Second), Actions: true}
		} else {
			step.Window = s.guessWindow(ctx.Now)
		}
	case "discussion":
		step.Window = s.guessWindow(ctx.Now)
	case "guess":
		return s.reveal(ctx.Now, "")
	case "reveal":
		if s.complete() {
			step.Finish = session.Finish(game.Completed)
		} else {
			step.Window = s.deal(ctx.Now)
		}
	}
	return step
}

func (s *state) complete() bool {
	limit := limits[s.config.Format]
	return len(s.history) >= 100 || s.config.Format < 3 && len(s.history) >= limit || s.config.Format >= 3 && slices.Max(s.Points) >= limit
}

func (Rules) SpectatorView(_ game.Context, s *state) View {
	v := View{Phase: s.phase, Language: s.config.Language, Round: len(s.history) + 1, Scores: s.Points, History: s.history}
	if s.phase != "chits" {
		v.Ramudu = s.IDs[slices.Index(s.deck, Ramudu)]
	}
	if s.phase == "reveal" {
		v.Round--
		if s.complete() {
			highest := slices.Max(s.Points)
			for i, id := range s.IDs {
				if s.Points[i] == highest {
					v.Winners = append(v.Winners, id)
				}
			}
		}
	}
	if s.phase == "discussion" || s.phase == "guess" {
		v.Claims = s.claims
	}
	return v
}

func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) View {
	v := r.SpectatorView(ctx, s)
	i := slices.Index(s.IDs, p.MemberID)
	if i >= 0 && s.opened[i] {
		v.OwnRole = s.deck[i]
	}
	return v
}

func (Rules) Results(s *state) game.Scores { return s.Scores() }
func (Rules) Cleanup(*state)               {}

type strategy struct{ session.BotLimits }

func (strategy) LegalActions(actions []Action) []Action { return actions }
func (strategy) Select(_ []Action, actions []Action, _ bot.Difficulty, rng *rand.Rand, _ *bot.Budget) int {
	return rng.IntN(len(actions))
}

func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, []Action]{
		Project: func(_ game.Context, _ Settings, s *state, p game.Participant, _ bot.Difficulty, _ uint64) ([]Action, bool) {
			i := slices.Index(s.IDs, p.MemberID)
			if i < 0 || s.phase != "guess" || s.deck[i] != Ramudu {
				return nil, false
			}
			var actions []Action
			for _, id := range s.IDs {
				if id != p.MemberID {
					actions = append(actions, Action{Guess: id})
				}
			}
			return actions, true
		}, Strategy: strategy{}})
}

// Package trivia runs simultaneous multiple-choice matches against a local bank.
package trivia

import (
	"math/rand/v2"
	"slices"
	"time"

	"ryevo/internal/game"
)

const (
	key       = "trivia"
	answering = "answering"
	revealing = "reveal"
	breakTime = "intermission"
)

var categories = []struct{ key, label string }{
	{"", "All categories"},
	{"general", "General Knowledge"},
	{"science", "Science and Technology"},
	{"programming", "Programming"},
	{"mathematics", "Mathematics"},
	{"geography", "Geography"},
	{"history", "History"},
	{"gaming", "Gaming"},
	{"entertainment", "Entertainment"},
}

var difficulties = []struct{ key, label string }{
	{"", "Mixed"}, {"easy", "Easy"}, {"medium", "Medium"}, {"hard", "Hard"},
}

var questionCounts = []int{5, 10, 15, 20}
var questionTimers = []int{10, 15, 20, 30}

type Rules struct{ bank []question }

type Settings struct {
	Count        *int `json:"questionCount"`
	Seconds      *int `json:"questionSeconds"`
	Difficulty   *int `json:"difficulty"`
	Category     *int `json:"category"`
	Reveal       *int `json:"revealSeconds"`
	Intermission *int `json:"intermissionSeconds"`
}

type Action struct {
	Choice *int `json:"choice"`
}

type submission struct {
	choice int
	points int
}

type state struct {
	questions                 []question
	answers                   map[string]submission
	points                    map[string]int
	index                     int
	stage                     string
	answerTime, reveal, pause time.Duration
	deadline                  time.Time
}

type Reveal struct {
	Correct     int            `json:"correct"`
	Explanation string         `json:"explanation"`
	Source      string         `json:"source,omitempty"`
	Earned      map[string]int `json:"earned"`
}

type View struct {
	Stage     string          `json:"stage"`
	Number    int             `json:"number"`
	Total     int             `json:"total"`
	Prompt    string          `json:"prompt,omitempty"`
	Choices   []string        `json:"choices,omitempty"`
	Category  string          `json:"category,omitempty"`
	Submitted int             `json:"submitted"`
	Eligible  int             `json:"eligible"`
	Standings []game.Standing `json:"standings"`
	Reveal    *Reveal         `json:"reveal,omitempty"`
}

type PlayerView struct {
	View
	OwnChoice *int `json:"ownChoice,omitempty"`
}

func (Rules) Definition() game.Definition {
	category := make([]game.IntegerChoice, 0, len(categories))
	for i, label := range categories {
		category = append(category, game.IntegerChoice{Value: i, Label: label.label})
	}
	difficulty := make([]game.IntegerChoice, 0, len(difficulties))
	for i, label := range difficulties {
		difficulty = append(difficulty, game.IntegerChoice{Value: i, Label: label.label})
	}
	counts := []game.IntegerChoice{
		{Value: 5, Label: "5 questions"}, {Value: 10, Label: "10 questions"},
		{Value: 15, Label: "15 questions"}, {Value: 20, Label: "20 questions"},
	}
	timers := []game.IntegerChoice{
		{Value: 10, Label: "10 seconds"}, {Value: 15, Label: "15 seconds"},
		{Value: 20, Label: "20 seconds"}, {Value: 30, Label: "30 seconds"},
	}
	return game.Definition{Key: key, Name: "Multiplayer Trivia", MinPlayers: 2, MaxPlayers: 12, ViewVersion: 1,
		Options: []game.IntegerOption{
			{Key: "questionCount", Label: "Question count", Min: 5, Max: 20, Default: 10, Choices: counts},
			{Key: "questionSeconds", Label: "Question timer", Min: 10, Max: 30, Default: 30, Choices: timers},
			{Key: "difficulty", Label: "Difficulty", Min: 0, Max: len(difficulties) - 1, Default: 0, Choices: difficulty},
			{Key: "category", Label: "Category", Min: 0, Max: len(categories) - 1, Default: 0, Choices: category},
			{Key: "revealSeconds", Label: "Reveal in seconds", Min: 2, Max: 12, Default: 5},
			{Key: "intermissionSeconds", Label: "Intermission in seconds", Min: 0, Max: 10, Default: 2},
		}}
}

func (r Rules) Settings(c Settings) (Settings, error) {
	for _, option := range []struct {
		target **int
		value  int
	}{{&c.Count, 10}, {&c.Seconds, 30}, {&c.Difficulty, 0}, {&c.Category, 0}, {&c.Reveal, 5}, {&c.Intermission, 2}} {
		if *option.target == nil {
			*option.target = new(option.value)
		}
	}
	if !slices.Contains(questionCounts, *c.Count) || !slices.Contains(questionTimers, *c.Seconds) ||
		*c.Category < 0 || *c.Category >= len(categories) || *c.Difficulty < 0 || *c.Difficulty >= len(difficulties) ||
		*c.Reveal < 2 || *c.Reveal > 12 || *c.Intermission < 0 || *c.Intermission > 10 || len(r.pool(c)) < *c.Count {
		return Settings{}, game.ErrInput
	}
	return c, nil
}

func (r Rules) pool(c Settings) []int {
	category, difficulty := categories[*c.Category].key, difficulties[*c.Difficulty].key
	pool := make([]int, 0, len(r.bank))
	for i, q := range r.bank {
		if (category == "" || category == q.Category) && (difficulty == "" || difficulty == q.Difficulty) {
			pool = append(pool, i)
		}
	}
	return pool
}

func (r Rules) Start(ctx game.Setup, c Settings) (game.Opening[*state], error) {
	rng := rand.New(rand.NewPCG(ctx.Seed, ctx.Seed^0x9e3779b97f4a7c15))
	pool := r.pool(c)
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	s := &state{
		questions: make([]question, 0, *c.Count), points: make(map[string]int, len(ctx.Players)),
		answerTime: time.Duration(*c.Seconds) * time.Second, reveal: time.Duration(*c.Reveal) * time.Second,
		pause: time.Duration(*c.Intermission) * time.Second,
	}
	for _, index := range pool[:*c.Count] {
		q := r.bank[index]
		order := rng.Perm(len(q.Choices))
		correct := q.Correct
		for i, j := range order {
			q.Choices[i] = r.bank[index].Choices[j]
			if j == correct {
				q.Correct = i
			}
		}
		s.questions = append(s.questions, q)
	}
	return game.Opening[*state]{State: s, Window: s.open(ctx.Now)}, nil
}

func (s *state) open(now time.Time) game.Window {
	s.stage = answering
	s.deadline = now.Add(s.answerTime)
	s.answers = make(map[string]submission, game.MaxPlayers)
	return game.Window{Kind: game.Round, Deadline: s.deadline, Actions: true}
}

func (Rules) ValidateAction(ctx game.Context, s *state, p game.Participant, a Action) error {
	_, locked := s.answers[p.MemberID]
	if s.stage != answering || a.Choice == nil || *a.Choice < 0 || *a.Choice > 3 || locked ||
		!ctx.Now.Before(s.deadline) || p.Forfeited || !p.Connected {
		return game.ErrRejected
	}
	return nil
}

func (Rules) ApplyAction(ctx game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	points := 0
	if *a.Choice == s.questions[s.index].Correct {
		remaining := min(s.answerTime, max(0, s.deadline.Sub(ctx.Now)))
		points = 100 + int(50*remaining/s.answerTime)
	}
	s.answers[p.MemberID] = submission{choice: *a.Choice, points: points}
	if s.allAnswered(ctx.Players) {
		return s.showAnswer(ctx.Now)
	}
	return game.Step[*state]{State: s}
}

func (s *state) allAnswered(players []game.Participant) bool {
	for _, p := range players {
		if _, locked := s.answers[p.MemberID]; !p.Forfeited && !locked {
			return false
		}
	}
	return true
}

func (s *state) showAnswer(now time.Time) game.Step[*state] {
	s.stage = revealing
	for id, answer := range s.answers {
		s.points[id] += answer.points
	}
	return game.Step[*state]{
		State: s, Window: &game.Window{Kind: game.Reveal, Deadline: now.Add(s.reveal)},
	}
}

func (Rules) OnEvent(ctx game.Context, s *state, event game.Event) game.Step[*state] {
	if event.Kind == game.Departed && s.stage == answering && s.allAnswered(ctx.Players) {
		return s.showAnswer(ctx.Now)
	}
	if event.Kind != game.Timeout {
		return game.Step[*state]{State: s}
	}
	if s.stage == answering {
		return s.showAnswer(ctx.Now)
	}
	if s.stage == revealing {
		if s.index+1 == len(s.questions) {
			return game.Step[*state]{State: s, Finish: &game.Finish{Outcome: game.Scored, Reason: game.Completed}}
		}
		if s.pause > 0 {
			s.stage = breakTime
			return game.Step[*state]{
				State: s, Window: &game.Window{Kind: game.Intermission, Deadline: ctx.Now.Add(s.pause)},
			}
		}
	}
	s.index++
	window := s.open(ctx.Now)
	return game.Step[*state]{State: s, Window: &window}
}

func (Rules) SpectatorView(ctx game.Context, s *state) View {
	v := View{
		Stage: s.stage, Number: s.index + 1, Total: len(s.questions), Standings: game.PlayerStandings(ctx.Players, s.points),
	}
	for _, p := range ctx.Players {
		if p.Forfeited {
			continue
		}
		v.Eligible++
		if _, locked := s.answers[p.MemberID]; locked {
			v.Submitted++
		}
	}
	q := s.questions[s.index]
	if s.stage != breakTime {
		v.Prompt, v.Choices, v.Category = q.Prompt, q.Choices[:], categoryLabel(q.Category)
	}
	if s.stage == revealing {
		earned := make(map[string]int, len(s.answers))
		for id, answer := range s.answers {
			earned[id] = answer.points
		}
		v.Reveal = &Reveal{Correct: q.Correct, Explanation: q.Explanation, Source: q.Source, Earned: earned}
	}
	return v
}

func (r Rules) PlayerView(ctx game.Context, s *state, p game.Participant) PlayerView {
	v := PlayerView{View: r.SpectatorView(ctx, s)}
	if a, ok := s.answers[p.MemberID]; ok && s.stage != breakTime {
		v.OwnChoice = &a.choice
	}
	return v
}

func (Rules) Results(s *state) game.Scores { return game.Scores{Players: s.points} }
func (Rules) Cleanup(*state)               {}

package wordchain

import (
	_ "embed"
	"maps"
	"math/rand/v2"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
	"slices"
	"strings"
	"time"
)

//go:embed english.txt
var words string

type Dictionary interface {
	Contains(string) bool
	Starting(byte) []string
}
type index struct {
	entries map[string]bool
	buckets [26][]string
}

func load(raw string) *index {
	d := &index{entries: map[string]bool{}}
	for _, w := range strings.Fields(raw) {
		if !d.entries[w] {
			d.entries[w] = true
			i := w[0] - 'a'
			d.buckets[i] = append(d.buckets[i], w)
		}
	}
	return d
}
func (d *index) Contains(w string) bool   { return d.entries[w] }
func (d *index) Starting(b byte) []string { return d.buckets[b-'a'] }

var english Dictionary = load(words)

type Settings struct {
	Mode   int `json:"mode"`
	Turn   int `json:"turnSeconds"`
	Min    int `json:"minLength"`
	Lives  int `json:"lives"`
	Rounds int `json:"rounds"`
	Letter int `json:"letter"`
}
type Action struct {
	Word string `json:"word"`
}
type Rules struct{}
type state struct {
	session.Roster
	config  Settings
	letter  byte
	lives   []int
	used    map[string]bool
	history []string
	turns   int
	notice  string
}
type View struct {
	Letter   string   `json:"letter"`
	History  []string `json:"history"`
	Scores   []int    `json:"scores"`
	Lives    []int    `json:"lives"`
	Turn     string   `json:"turn"`
	Notice   string   `json:"notice"`
	Survival bool     `json:"survival"`
}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "word-chain", Name: "Word Chain", MinPlayers: 2, MaxPlayers: 12, ViewVersion: 1, AllowActiveSpectating: true, Options: []game.IntegerOption{
		session.Choice("mode", "Mode", "Classic", "Survival", "Score Attack"),
		{Key: "turnSeconds", Label: "Seconds per turn", Min: 10, Max: 30, Default: 15, Choices: []game.IntegerChoice{{Value: 10, Label: "10"}, {Value: 15, Label: "15"}, {Value: 20, Label: "20"}, {Value: 30, Label: "30"}}},
		{Key: "minLength", Label: "Minimum letters", Min: 2, Max: 5, Default: 3}, {Key: "lives", Label: "Survival lives", Min: 1, Max: 5, Default: 3}, {Key: "rounds", Label: "Rounds (Classic and Score Attack)", Min: 1, Max: 30, Default: 5}, {Key: "letter", Label: "Starting letter (0 random, 1 A to 26 Z)", Min: 0, Max: 26}}}
}
func (Rules) Settings(c Settings) (Settings, error) {
	if c.Turn == 0 {
		c.Turn = 15
	}
	if c.Min == 0 {
		c.Min = 3
	}
	if c.Lives == 0 {
		c.Lives = 3
	}
	if c.Rounds == 0 {
		c.Rounds = 5
	}
	if !slices.Contains([]int{10, 15, 20, 30}, c.Turn) || c.Min < 2 || c.Min > 5 || c.Mode < 0 || c.Mode > 2 || c.Lives < 1 || c.Lives > 5 || c.Rounds < 1 || c.Rounds > 30 || c.Letter < 0 || c.Letter > 26 {
		return c, game.ErrInput
	}
	return c, nil
}
func (Rules) Start(g game.Setup, c Settings) (game.Opening[*state], error) {
	letter := c.Letter
	if letter == 0 {
		letter = int(g.Seed%26) + 1
	}
	s := &state{Roster: session.New(g), config: c, letter: byte('a' + letter - 1), lives: make([]int, len(g.Players)), used: map[string]bool{}, history: []string{}}
	for i := range s.lives {
		s.lives[i] = c.Lives
		if c.Mode == 1 {
			s.Points[i] = c.Lives
		}
	}
	return game.Opening[*state]{State: s, Window: *session.Window(g.Now, c.Turn), Duration: 2 * time.Hour}, nil
}
func normalize(raw string) string {
	if len(raw) > 64 {
		return ""
	}
	w := strings.TrimSpace(raw)
	for _, c := range w {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			return ""
		}
	}
	return strings.ToLower(w)
}
func (s *state) valid(w string) bool {
	return len(w) >= s.config.Min && w[0] == s.letter && !s.used[w] && english.Contains(w)
}
func (Rules) ValidateAction(_ game.Context, s *state, p game.Participant, a Action) error {
	w := normalize(a.Word)
	if p.MemberID != s.Current() || w == "" || (!s.valid(w) && s.config.Mode != 1) {
		return game.ErrRejected
	}
	return nil
}
func (s *state) advance(c game.Context) game.Step[*state] {
	s.turns++
	active := 0
	for i, p := range c.Players {
		if !p.Forfeited && s.lives[i] > 0 {
			active++
		}
	}
	if active <= 1 || s.config.Mode != 1 && s.turns >= len(c.Players)*s.config.Rounds {
		return game.Step[*state]{State: s, Finish: session.Finish(game.Completed)}
	}
	s.Next(c.Players, func(i int) bool { return s.lives[i] > 0 })
	return game.Step[*state]{State: s, Window: session.Window(c.Now, s.config.Turn)}
}
func (s *state) miss(c game.Context) game.Step[*state] {
	s.notice = c.Players[s.Seat].Name + " missed a turn."
	if s.config.Mode == 1 {
		s.lives[s.Seat]--
		s.Points[s.Seat] = s.lives[s.Seat]
		if s.lives[s.Seat] == 0 {
			s.notice = c.Players[s.Seat].Name + " was eliminated."
		}
	}
	return s.advance(c)
}
func (Rules) ApplyAction(c game.Context, s *state, _ game.Participant, a Action) game.Step[*state] {
	w := normalize(a.Word)
	if !s.valid(w) {
		return s.miss(c)
	}
	s.notice = ""
	s.used[w] = true
	s.history = append(s.history, w)
	if len(s.history) > 12 {
		s.history = s.history[1:]
	}
	s.letter = w[len(w)-1]
	if s.config.Mode == 0 {
		s.Points[s.Seat]++
	}
	if s.config.Mode == 2 {
		s.Points[s.Seat] += 1 + min(5, len(w)-s.config.Min)
	}
	return s.advance(c)
}
func (Rules) OnEvent(c game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.Timeout {
		if e.Timer == game.MatchLimit {
			return game.Step[*state]{State: s, Finish: session.Finish(game.LimitReached)}
		}
		return s.miss(c)
	}
	if e.Kind == game.Departed {
		active := 0
		for i, p := range c.Players {
			if !p.Forfeited && s.lives[i] > 0 {
				active++
			}
		}
		if active <= 1 {
			return game.Step[*state]{State: s, Finish: session.Finish(game.Forfeit)}
		}
		if e.Player.MemberID == s.Current() {
			return s.advance(c)
		}
	}
	return game.Step[*state]{State: s}
}
func (Rules) SpectatorView(_ game.Context, s *state) View {
	return View{string(s.letter), s.history, s.Points, s.lives, s.Current(), s.notice, s.config.Mode == 1}
}
func (r Rules) PlayerView(c game.Context, s *state, _ game.Participant) View {
	return r.SpectatorView(c, s)
}
func (Rules) Results(s *state) game.Scores { return s.Scores() }
func (Rules) Cleanup(*state)               {}

type knowledge struct {
	used    map[string]bool
	letter  byte
	minimum int
}
type strategy struct{ session.BotLimits }

func (strategy) LegalActions(k knowledge) []Action {
	var a []Action
	for _, w := range english.Starting(k.letter) {
		if !k.used[w] && len(w) >= k.minimum {
			a = append(a, Action{w})
			if len(a) == 256 {
				break
			}
		}
	}
	return a
}
func (strategy) Select(k knowledge, a []Action, d bot.Difficulty, r *rand.Rand, b *bot.Budget) int {
	best, score := 0, -10000
	counts := [26]int{}
	if d == bot.Hard || d == bot.Expert {
		for i := range counts {
			for _, w := range english.Starting(byte('a' + i)) {
				if len(w) >= k.minimum && !k.used[w] {
					counts[i]++
				}
			}
		}
	}
	for i, x := range a {
		if !b.Visit() {
			break
		}
		v := r.IntN(16)
		switch d {
		case bot.Easy:
			v -= len(x.Word) * 4
		case bot.Medium:
			v += len(x.Word) * 2
		default:
			v -= counts[x.Word[len(x.Word)-1]-'a']
			if d == bot.Expert {
				v = v*2 + len(x.Word)
			}
		}
		if v > score {
			score, best = v, i
		}
	}
	return best
}
func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, knowledge]{Project: func(_ game.Context, _ Settings, s *state, p game.Participant, d bot.Difficulty, seed uint64) (knowledge, bool) {
		if p.MemberID != s.Current() || d == bot.Easy && seed%12 == 0 {
			return knowledge{}, false
		}
		return knowledge{maps.Clone(s.used), s.letter, s.config.Min}, true
	}, Strategy: strategy{}})
}

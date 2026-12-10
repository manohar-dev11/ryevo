package typing

import (
	_ "embed"
	"fmt"
	"math/rand/v2"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
	"slices"
	"strings"
	"time"
)

//go:embed passages.txt
var library string
var passages = strings.Split(strings.TrimSpace(strings.ReplaceAll(library, "\r", "")), "\n")

type Settings struct {
	Mode       int `json:"mode"`
	Difficulty int `json:"difficulty"`
	Seconds    int `json:"seconds"`
}
type Action struct {
	Offset *int   `json:"offset"`
	Text   string `json:"text"`
}
type Progress struct {
	Correct  int  `json:"correct"`
	Errors   int  `json:"errors"`
	WPM      int  `json:"wpm"`
	Accuracy int  `json:"accuracy"`
	FinishMS int  `json:"finishMs,omitempty"`
	Flagged  bool `json:"flagged,omitempty"`
}
type state struct {
	session.Roster
	config   Settings
	passage  string
	start    time.Time
	ended    time.Time
	progress []Progress
	last     []time.Time
}
type View struct {
	Passage  string     `json:"passage"`
	Progress []Progress `json:"progress"`
}
type Rules struct{}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "typing-race", Name: "Typing Race", MinPlayers: 2, MaxPlayers: 12, ViewVersion: 1, AllowActiveSpectating: true, ProgressInterval: 300 * time.Millisecond, MinimumComputerDelay: 650 * time.Millisecond, Options: []game.IntegerOption{
		session.Choice("mode", "Race format", "Sprint", "Standard race", "Timed challenge"),
		session.Choice("difficulty", "Passage difficulty", "Easy", "Medium", "Hard", "Expert"),
		{Key: "seconds", Label: "Time limit (seconds)", Min: 15, Max: 300, Default: 90}}}
}
func (Rules) Settings(c Settings) (Settings, error) {
	if c.Seconds == 0 {
		c.Seconds = 90
	}
	if c.Mode < 0 || c.Mode > 2 || c.Difficulty < 0 || c.Difficulty > 3 || c.Seconds < 15 || c.Seconds > 300 {
		return c, game.ErrInput
	}
	return c, nil
}
func (Rules) Start(g game.Setup, c Settings) (game.Opening[*state], error) {
	rng := bot.Random(g.Seed)
	items := passages[c.Difficulty*26 : (c.Difficulty+1)*26]
	order := rng.Perm(len(items))
	p := items[order[0]]
	if c.Mode != 0 {
		count := 2
		if c.Mode == 2 {
			count = 8
		}
		for _, i := range order[1:count] {
			p += " " + items[i]
		}
	}
	s := &state{Roster: session.New(g), config: c, passage: p, start: g.Now, last: make([]time.Time, len(g.Players)), progress: make([]Progress, len(g.Players))}
	for i := range s.progress {
		s.progress[i].Accuracy = 100
	}
	return game.Opening[*state]{State: s, Window: game.Window{Kind: game.Round, Actions: true, Deadline: g.Now.Add(time.Duration(c.Seconds) * time.Second)}}, nil
}
func (Rules) ValidateAction(c game.Context, s *state, p game.Participant, a Action) error {
	i := slices.Index(s.IDs, p.MemberID)
	if i < 0 || a.Offset == nil || *a.Offset != s.progress[i].Correct || s.progress[i].FinishMS != 0 || len(a.Text) == 0 || len(a.Text) > 24 || c.Now.Before(s.last[i].Add(240*time.Millisecond)) {
		return game.ErrRejected
	}
	for _, ch := range a.Text {
		if ch < 32 || ch > 126 {
			return game.ErrRejected
		}
	}
	return nil
}
func (Rules) ApplyAction(c game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	i := slices.Index(s.IDs, p.MemberID)
	r := &s.progress[i]
	s.last[i] = c.Now
	for j := range len(a.Text) {
		if a.Text[j] != s.passage[r.Correct] {
			r.Errors++
			continue
		}
		r.Correct++
		if r.Correct == len(s.passage) {
			break
		}
	}
	ms := max(int(c.Now.Sub(s.start).Milliseconds()), 1)
	r.Accuracy = 100 * r.Correct / max(1, r.Correct+r.Errors)
	r.WPM = 12000 * r.Correct / ms
	if r.Correct > 8+ms*25/1000 {
		r.Flagged = true
	}
	if r.Correct == len(s.passage) {
		r.FinishMS = ms
	}
	s.Points[i] = r.Correct*101 + r.Accuracy
	if s.config.Mode != 2 && r.FinishMS > 0 {
		s.Points[i] = 1000000 - ms
	}
	if r.Flagged {
		s.Points[i] = -1
	}
	if r.FinishMS > 0 && !r.Flagged && s.config.Mode == 0 || s.done(c) {
		s.ended = c.Now
		return game.Step[*state]{State: s, Finish: session.Finish(game.Completed)}
	}
	return game.Step[*state]{State: s}
}
func (s *state) done(c game.Context) bool {
	for i, p := range c.Players {
		if !p.Forfeited && s.progress[i].FinishMS == 0 {
			return false
		}
	}
	return true
}
func (Rules) OnEvent(c game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.Timeout || e.Kind == game.Departed && (session.Remaining(c.Players) < 2 || s.done(c)) {
		s.ended = minTime(c.Now, s.start.Add(time.Duration(s.config.Seconds)*time.Second))
		return game.Step[*state]{State: s, Finish: session.Finish(game.Completed)}
	}
	return game.Step[*state]{State: s}
}
func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
func (s *state) at(now time.Time) []Progress {
	progress := slices.Clone(s.progress)
	for i := range progress {
		r := &progress[i]
		if r.FinishMS == 0 && now.After(s.start) {
			r.WPM = 12000 * r.Correct / max(1, int(now.Sub(s.start).Milliseconds()))
		}
	}
	return progress
}
func (Rules) SpectatorView(c game.Context, s *state) View { return View{s.passage, s.at(c.Now)} }
func (r Rules) PlayerView(c game.Context, s *state, _ game.Participant) View {
	return r.SpectatorView(c, s)
}
func (Rules) Results(s *state) game.Scores {
	result := s.Scores()
	result.Details = map[string]string{}
	result.Unranked = map[string]bool{}
	progress := s.at(s.ended)
	for i, id := range s.IDs {
		r := progress[i]
		summary := fmt.Sprintf("%d WPM · %d%% accuracy · %d correct · %d errors", r.WPM, r.Accuracy, r.Correct, r.Errors)
		if r.FinishMS > 0 {
			summary += fmt.Sprintf(" · %.3f s", float64(r.FinishMS)/1000)
		}
		if r.Flagged {
			summary += " · Unranked pace"
			result.Unranked[id] = true
		}
		result.Details[id] = summary
	}
	return result
}
func (Rules) Cleanup(*state) {}

type strategy struct{ session.BotLimits }

func (strategy) LegalActions(a Action) []Action                                       { return []Action{a} }
func (strategy) Select(Action, []Action, bot.Difficulty, *rand.Rand, *bot.Budget) int { return 0 }
func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, Action]{Project: func(c game.Context, _ Settings, s *state, p game.Participant, d bot.Difficulty, seed uint64) (Action, bool) {
		i := slices.Index(s.IDs, p.MemberID)
		if i < 0 || s.progress[i].FinishMS > 0 {
			return Action{}, false
		}
		ranges := map[bot.Difficulty][2]int{bot.Easy: {20, 35}, bot.Medium: {35, 55}, bot.Hard: {55, 80}, bot.Expert: {80, 110}}
		bounds := ranges[d]
		rng := bot.Random(seed)
		wpm := bounds[0] + rng.IntN(bounds[1]-bounds[0]+1)
		start := s.progress[i].Correct
		next := max(start+1, min(start+24, int(c.Now.Sub(s.start).Milliseconds()+650)*wpm/12000))
		text := s.passage[start:min(next, len(s.passage))]
		if rng.IntN(12) == 0 {
			text = "~"
		}
		return Action{new(start), text}, true
	}, Strategy: strategy{}})
}

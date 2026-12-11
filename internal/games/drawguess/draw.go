package drawguess

import (
	_ "embed"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
)

//go:embed prompts.txt
var content string
var categories = strings.Split(strings.TrimSpace(content), "\n")

const maxPoints = 1800
const maxStrokes = 96

var palette = [...]string{"#263645", "#ac3d4b", "#245f9e", "#27705d", "#8250aa", "#af5919", "#b58517"}

type Settings struct {
	Mode       int    `json:"mode"`
	Seconds    int    `json:"seconds"`
	Rounds     int    `json:"rounds"`
	Difficulty int    `json:"difficulty"`
	Category   int    `json:"category"`
	Hints      int    `json:"hints"`
	Tools      int    `json:"tools"`
	Words      string `json:"words,omitempty"`
}
type Stroke struct {
	Color  int   `json:"color"`
	Width  int   `json:"width"`
	Points []int `json:"points"`
}
type Action struct {
	Stroke *Stroke `json:"stroke,omitempty"`
	Guess  string  `json:"guess,omitempty"`
	Tool   string  `json:"tool,omitempty"`
}
type Round struct {
	Answer string `json:"answer"`
	Points []int  `json:"points"`
}
type View struct {
	Drawer     string   `json:"drawer"`
	Round      int      `json:"round"`
	Scores     []int    `json:"scores"`
	Strokes    []Stroke `json:"strokes"`
	Palette    []string `json:"palette"`
	Mask       string   `json:"mask"`
	Word       string   `json:"word,omitempty"`
	Reveal     *Round   `json:"reveal,omitempty"`
	Guessed    []bool   `json:"guessed"`
	Attempts   []string `json:"attempts"`
	OwnCorrect bool     `json:"ownCorrect,omitempty"`
	Basic      bool     `json:"basic"`
}
type state struct {
	session.Roster
	config          Settings
	prompts         []string
	random          *rand.Rand
	word            string
	index           int
	strokes, redo   []Stroke
	points          int
	start, deadline time.Time
	guessed         []bool
	award           []int
	last            []time.Time
	history         []string
	reveal          *Round
	template        []Stroke
}
type Rules struct{}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "draw-and-guess", Name: "Draw and Guess", MinPlayers: 3, MaxPlayers: 12, MinHumanPlayers: 1, ViewVersion: 1, AllowActiveSpectating: true, AllowHostRoundSkip: true, ProgressInterval: 180 * time.Millisecond, MinimumComputerDelay: 500 * time.Millisecond, Options: []game.IntegerOption{
		session.Choice("mode", "Game mode", "Classic", "Quick Draw", "Custom words"),
		{Key: "seconds", Label: "Drawing time (seconds)", Min: 30, Max: 120, Default: 60, Choices: []game.IntegerChoice{{Value: 30, Label: "30"}, {Value: 60, Label: "60"}, {Value: 90, Label: "90"}, {Value: 120, Label: "120"}}},
		{Key: "rounds", Label: "Drawing rounds", Min: 3, Max: 36, Default: 6},
		session.Choice("difficulty", "Word difficulty", "Mixed", "Short words", "Long words"),
		session.Choice("category", "Category", "All", "Objects", "Animals", "Food", "Places", "Activities", "Technology", "Indian everyday life", "Music"),
		session.Choice("hints", "Letter hints", "Halfway", "Off", "Every third of the round"),
		session.Choice("tools", "Drawing tools", "All tools", "Pen only"),
	}, TextOption: &game.TextOption{Key: "words", Label: "Custom words (comma separated)", MaxBytes: 600}}
}
func normalize(input string) string {
	if len(input) > 60 {
		return ""
	}
	word := strings.ToLower(strings.Join(strings.Fields(input), " "))
	for _, c := range word {
		if (c < 'a' || c > 'z') && c != ' ' && c != '-' {
			return ""
		}
	}
	return word
}
func customWords(input string) []string {
	if len(input) > 600 {
		return nil
	}
	items := strings.Split(input, ",")
	if len(items) < 3 || len(items) > 30 {
		return nil
	}
	words := make([]string, 0, len(items))
	for _, item := range items {
		word := normalize(item)
		if len(word) < 2 || len(word) > 24 || slices.Contains(words, word) {
			return nil
		}
		words = append(words, word)
	}
	return words
}
func (Rules) Settings(c Settings) (Settings, error) {
	if c.Seconds == 0 {
		c.Seconds = 60
	}
	if c.Rounds == 0 {
		c.Rounds = 6
	}
	if !slices.Contains([]int{30, 60, 90, 120}, c.Seconds) || c.Rounds < 3 || c.Rounds > 36 || c.Mode < 0 || c.Mode > 2 || c.Difficulty < 0 || c.Difficulty > 2 ||
		c.Category < 0 || c.Category > len(categories) || c.Hints < 0 || c.Hints > 2 || c.Tools < 0 || c.Tools > 1 {
		return c, game.ErrInput
	}
	if c.Mode == 1 {
		c.Seconds = min(c.Seconds, 30)
	}
	if c.Mode == 2 && len(customWords(c.Words)) == 0 {
		return c, game.ErrInput
	}
	if c.Mode != 2 {
		c.Words = ""
	}
	return c, nil
}
func bank(c Settings) []string {
	if c.Mode == 2 {
		return customWords(c.Words)
	}
	selected := categories
	if c.Category > 0 {
		selected = categories[c.Category-1 : c.Category]
	}
	var words []string
	for _, row := range selected {
		for _, entry := range strings.Fields(row) {
			word := strings.ReplaceAll(entry, "_", " ")
			if c.Difficulty == 1 && len(word) > 5 || c.Difficulty == 2 && len(word) < 7 || slices.Contains(words, word) {
				continue
			}
			words = append(words, word)
		}
	}
	if len(words) == 0 {
		return strings.Fields(categories[0])
	}
	return words
}
func (Rules) Start(g game.Setup, c Settings) (game.Opening[*state], error) {
	n := len(g.Players)
	s := &state{Roster: session.New(g), config: c, random: bot.Random(g.Seed), prompts: bank(c), guessed: make([]bool, n), award: make([]int, n), last: make([]time.Time, n)}
	s.random.Shuffle(len(s.prompts), func(i, j int) { s.prompts[i], s.prompts[j] = s.prompts[j], s.prompts[i] })
	return game.Opening[*state]{State: s, Window: *s.begin(g.Context), Duration: 90 * time.Minute}, nil
}
func (s *state) begin(c game.Context) *game.Window {
	s.reveal = nil
	s.strokes = []Stroke{}
	s.redo = nil
	s.points = 0
	s.history = []string{}
	clear(s.guessed)
	clear(s.award)
	clear(s.last)
	s.start = c.Now
	s.deadline = c.Now.Add(time.Duration(s.config.Seconds) * time.Second)
	if len(slices.DeleteFunc(slices.Clone(c.Players), func(p game.Participant) bool { return p.Computer || p.Forfeited })) == 1 && !c.Players[s.Seat].Computer {
		s.Next(c.Players, func(i int) bool { return c.Players[i].Computer })
	}
	s.word = s.prompts[s.index%len(s.prompts)]
	s.template = nil
	if c.Players[s.Seat].Computer {
		sample := templates[(s.index+s.random.IntN(len(templates)))%len(templates)]
		s.word, s.template = sample.word, sample.strokes
	}
	return &game.Window{Kind: game.Round, Deadline: s.deadline, Actions: true}
}
func validStroke(stroke *Stroke) bool {
	if stroke.Color < -1 || stroke.Color >= len(palette) || stroke.Width < 1 || stroke.Width > 24 || len(stroke.Points) < 4 || len(stroke.Points) > 128 || len(stroke.Points)%2 != 0 {
		return false
	}
	for _, point := range stroke.Points {
		if point < 0 || point > 1000 {
			return false
		}
	}
	return true
}
func (Rules) ValidateAction(c game.Context, s *state, p game.Participant, a Action) error {
	i := slices.Index(s.IDs, p.MemberID)
	if i < 0 || s.reveal != nil || !c.Now.Before(s.deadline) || c.Now.Before(s.last[i].Add(140*time.Millisecond)) {
		return game.ErrRejected
	}
	if i != s.Seat {
		if !p.Computer && !s.guessed[i] && a.Stroke == nil && a.Tool == "" && normalize(a.Guess) != "" {
			return nil
		}
		return game.ErrRejected
	}
	if a.Guess != "" {
		return game.ErrRejected
	}
	if a.Stroke != nil && a.Tool == "" && validStroke(a.Stroke) && len(s.strokes) < maxStrokes && s.points+len(a.Stroke.Points)/2 <= maxPoints &&
		(s.config.Tools == 0 || a.Stroke.Color >= 0) {
		return nil
	}
	if a.Stroke == nil {
		switch a.Tool {
		case "undo", "clear":
			if s.config.Tools == 0 && len(s.strokes) > 0 {
				return nil
			}
		case "redo":
			if s.config.Tools == 0 && len(s.redo) > 0 {
				return nil
			}
		}
	}
	return game.ErrRejected
}
func (s *state) allGuessed(c game.Context) bool {
	for i, p := range c.Players {
		if i != s.Seat && !p.Computer && !p.Forfeited && !s.guessed[i] {
			return false
		}
	}
	return true
}
func (Rules) ApplyAction(c game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	i := slices.Index(s.IDs, p.MemberID)
	s.last[i] = c.Now
	if a.Stroke != nil {
		s.strokes = append(s.strokes, *a.Stroke)
		s.points += len(a.Stroke.Points) / 2
		s.redo = nil
	}
	switch a.Tool {
	case "clear":
		s.strokes = []Stroke{}
		s.redo = nil
		s.points = 0
	case "undo":
		last := len(s.strokes) - 1
		s.redo = append(s.redo, s.strokes[last])
		s.points -= len(s.strokes[last].Points) / 2
		s.strokes = s.strokes[:last]
	case "redo":
		last := len(s.redo) - 1
		stroke := s.redo[last]
		s.strokes = append(s.strokes, stroke)
		s.redo = s.redo[:last]
		s.points += len(stroke.Points) / 2
	}
	if a.Guess != "" {
		word := normalize(a.Guess)
		if word == s.word {
			s.guessed[i] = true
			s.award[i] = 100 + int(100*s.deadline.Sub(c.Now)/s.deadline.Sub(s.start))
			s.award[s.Seat] += 50
			if s.allGuessed(c) {
				return s.finishRound(c.Now)
			}
		} else {
			// A wrong guess can disclose part of the solution. Publish the attempt without its text.
			s.history = append(s.history, p.Name)
			if len(s.history) > 8 {
				s.history = s.history[1:]
			}
		}
	}
	return game.Step[*state]{State: s}
}
func (s *state) finishRound(now time.Time) game.Step[*state] {
	for i, points := range s.award {
		s.Points[i] += points
	}
	s.reveal = &Round{Answer: s.word, Points: slices.Clone(s.award)}
	return game.Step[*state]{State: s, Window: &game.Window{Kind: game.Reveal, Deadline: now.Add(2500 * time.Millisecond)}}
}
func (Rules) OnEvent(c game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.HostSkipped {
		return s.advanceRound(c)
	}
	if e.Kind == game.Departed {
		humans := 0
		for _, p := range c.Players {
			if !p.Computer && !p.Forfeited {
				humans++
			}
		}
		if humans == 0 || session.Remaining(c.Players) < 2 {
			return game.Step[*state]{State: s, Finish: session.Finish(game.Forfeit)}
		}
		if s.reveal == nil && (e.Player.MemberID == s.Current() || s.allGuessed(c)) {
			return s.finishRound(c.Now)
		}
	}
	if e.Kind != game.Timeout {
		return game.Step[*state]{State: s}
	}
	switch e.Timer {
	case game.MatchLimit:
		return game.Step[*state]{State: s, Finish: session.Finish(game.LimitReached)}
	case game.Round:
		return s.finishRound(c.Now)
	case game.Reveal:
		return s.advanceRound(c)
	}
	return game.Step[*state]{State: s}
}

func (s *state) advanceRound(c game.Context) game.Step[*state] {
	s.index++
	if s.index >= s.config.Rounds {
		return game.Step[*state]{State: s, Finish: session.Finish(game.Completed)}
	}
	s.Next(c.Players, nil)
	return game.Step[*state]{State: s, Window: s.begin(c)}
}
func (s *state) mask(now time.Time) string {
	reveal := 0
	spent := now.Sub(s.start)
	duration := s.deadline.Sub(s.start)
	if s.config.Hints == 0 && spent*2 >= duration {
		reveal = 1
	}
	if s.config.Hints == 2 {
		reveal = min(2, int(spent*3/duration))
	}
	letters := []byte(s.word)
	for i, c := range letters {
		if c != ' ' && c != '-' && i >= min(reveal, len(letters)-1) {
			letters[i] = '_'
		}
	}
	return string(letters)
}
func (Rules) SpectatorView(c game.Context, s *state) View {
	return View{Drawer: s.Current(), Round: s.index + 1, Scores: s.Points, Strokes: s.strokes, Palette: palette[:], Mask: s.mask(c.Now), Reveal: s.reveal, Guessed: s.guessed, Attempts: s.history, Basic: s.config.Tools == 1}
}
func (r Rules) PlayerView(c game.Context, s *state, p game.Participant) View {
	v := r.SpectatorView(c, s)
	if p.MemberID == s.Current() {
		v.Word = s.word
	}
	if i := slices.Index(s.IDs, p.MemberID); i >= 0 {
		v.OwnCorrect = s.guessed[i]
	}
	return v
}
func (Rules) Results(s *state) game.Scores { return s.Scores() }
func (Rules) Cleanup(*state)               {}

type strategy struct{ session.BotLimits }

func (strategy) LegalActions(a Action) []Action                                       { return []Action{a} }
func (strategy) Select(Action, []Action, bot.Difficulty, *rand.Rand, *bot.Budget) int { return 0 }

func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, Action]{Project: func(_ game.Context, _ Settings, s *state, p game.Participant, d bot.Difficulty, _ uint64) (Action, bool) {
		if p.MemberID != s.Current() || len(s.strokes) >= len(s.template) || s.reveal != nil {
			return Action{}, false
		}
		stroke := s.template[len(s.strokes)]
		if d == bot.Easy {
			stroke.Color = 0
			stroke.Width = 7
		}
		if d == bot.Expert {
			stroke.Width = max(5, stroke.Width-2)
		}
		return Action{Stroke: &stroke}, true
	}, Strategy: strategy{}})
}

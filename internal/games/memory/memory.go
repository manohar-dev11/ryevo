package memory

import (
	"math/rand/v2"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
	"slices"
	"time"
)

type Settings struct {
	Board  int `json:"board"`
	Theme  int `json:"theme"`
	Turn   int `json:"turnSeconds"`
	Reveal int `json:"revealMs"`
}
type Action struct {
	Card *int `json:"card"`
}
type state struct {
	session.Roster
	config                   Settings
	deck                     []int
	visible, owner           []int
	observations             []int // Positions in most-recently-revealed order, bounded by board size.
	observed                 []int // Written only on public reveals.
	first, second, remaining int
}

var boards = [][2]int{{4, 4}, {4, 6}, {6, 6}, {6, 8}}

type Rules struct{}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "memory-cards", Name: "Memory Cards", MinPlayers: 2, MaxPlayers: 6, ViewVersion: 1, AllowActiveSpectating: true, Options: []game.IntegerOption{
		session.Choice("board", "Board dimensions", "4 × 4", "4 × 6", "6 × 6", "6 × 8"), session.Choice("theme", "Card theme", "Geometry", "Space", "Food", "Animals", "Classic symbols"),
		{Key: "turnSeconds", Label: "Seconds per turn", Min: 5, Max: 60, Default: 20}, {Key: "revealMs", Label: "Mismatch reveal (milliseconds)", Min: 500, Max: 3000, Default: 1200}}}
}
func (Rules) Settings(c Settings) (Settings, error) {
	if c.Turn == 0 {
		c.Turn = 20
	}
	if c.Reveal == 0 {
		c.Reveal = 1200
	}
	if c.Board < 0 || c.Board >= len(boards) || c.Theme < 0 || c.Theme > 4 || c.Turn < 5 || c.Turn > 60 || c.Reveal < 500 || c.Reveal > 3000 {
		return c, game.ErrInput
	}
	return c, nil
}
func (Rules) Start(g game.Setup, c Settings) (game.Opening[*state], error) {
	n := boards[c.Board][0] * boards[c.Board][1]
	s := &state{Roster: session.New(g), config: c, deck: make([]int, n), visible: make([]int, n), owner: make([]int, n), observed: make([]int, n), first: -1, second: -1, remaining: n / 2}
	for i := range s.deck {
		s.deck[i] = 1 + i/2
	}
	bot.Random(g.Seed).Shuffle(n, func(i, j int) { s.deck[i], s.deck[j] = s.deck[j], s.deck[i] })
	return game.Opening[*state]{State: s, Window: *session.Window(g.Now, c.Turn), Duration: time.Hour}, nil
}
func (Rules) ValidateAction(_ game.Context, s *state, p game.Participant, a Action) error {
	if p.MemberID != s.Current() || a.Card == nil || *a.Card < 0 || *a.Card >= len(s.deck) || s.visible[*a.Card] != 0 || s.second >= 0 {
		return game.ErrRejected
	}
	return nil
}
func (Rules) ApplyAction(c game.Context, s *state, _ game.Participant, a Action) game.Step[*state] {
	i := *a.Card
	s.visible[i] = s.deck[i]
	s.observed[i] = s.visible[i]
	s.observations = append(slices.DeleteFunc(s.observations, func(v int) bool { return v == i }), i)
	if s.first < 0 {
		s.first = i
		return game.Step[*state]{State: s}
	}
	if s.visible[s.first] == s.visible[i] {
		s.Points[s.Seat]++
		s.remaining--
		s.owner[s.first], s.owner[i] = s.Seat+1, s.Seat+1
		s.first = -1
		if s.remaining == 0 {
			return game.Step[*state]{State: s, Finish: session.Finish(game.Completed)}
		}
		return game.Step[*state]{State: s, Window: session.Window(c.Now, s.config.Turn)}
	}
	s.second = i
	return game.Step[*state]{State: s, Window: &game.Window{Kind: game.Reveal, Deadline: c.Now.Add(time.Duration(s.config.Reveal) * time.Millisecond)}}
}
func (Rules) OnEvent(c game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.Timeout && e.Timer == game.MatchLimit {
		return game.Step[*state]{State: s, Finish: session.Finish(game.LimitReached)}
	}
	if e.Kind == game.Departed && session.Remaining(c.Players) <= 1 {
		return game.Step[*state]{State: s, Finish: session.Finish(game.Forfeit)}
	}
	if e.Kind == game.Timeout || e.Kind == game.Departed && s.Current() == e.Player.MemberID {
		for _, i := range []int{s.first, s.second} {
			if i >= 0 {
				s.visible[i] = 0
			}
		}
		s.first, s.second = -1, -1
		s.Next(c.Players, nil)
		return game.Step[*state]{State: s, Window: session.Window(c.Now, s.config.Turn)}
	}
	return game.Step[*state]{State: s}
}

type View struct {
	Columns   int    `json:"columns"`
	Theme     int    `json:"theme"`
	Cards     []int  `json:"cards"`
	Owners    []int  `json:"owners"`
	Scores    []int  `json:"scores"`
	Remaining int    `json:"remaining"`
	Turn      string `json:"turn"`
	Reveal    bool   `json:"reveal"`
}

func (Rules) SpectatorView(_ game.Context, s *state) View {
	return View{boards[s.config.Board][1], s.config.Theme, s.visible, s.owner, s.Points, s.remaining, s.Current(), s.second >= 0}
}
func (r Rules) PlayerView(c game.Context, s *state, _ game.Participant) View {
	return r.SpectatorView(c, s)
}
func (Rules) Results(s *state) game.Scores { return s.Scores() }
func (Rules) Cleanup(*state)               {}

type recall struct {
	known, visible []int
	first          int
}

func observe(s *state, d bot.Difficulty, seed uint64) recall {
	capacity := map[bot.Difficulty]int{bot.Easy: 4, bot.Medium: 12, bot.Hard: 32, bot.Expert: 48}[d]
	k := recall{make([]int, len(s.visible)), slices.Clone(s.visible), s.first}
	for _, i := range s.observations[max(0, len(s.observations)-capacity):] {
		if d == bot.Medium && (uint64(i)+seed)%8 == 0 {
			continue
		}
		k.known[i] = s.observed[i]
	}
	return k
}

type strategy struct{ session.BotLimits }

func (strategy) LegalActions(k recall) []Action {
	var a []Action
	for i, v := range k.visible {
		if v == 0 {
			a = append(a, Action{new(i)})
		}
	}
	return a
}
func (strategy) Select(k recall, a []Action, d bot.Difficulty, r *rand.Rand, _ *bot.Budget) int {
	if d == bot.Easy && r.IntN(3) != 0 {
		return r.IntN(len(a))
	}
	seen := map[int]int{}
	var unseen []int
	for i, x := range a {
		id := k.known[*x.Card]
		if id == 0 {
			unseen = append(unseen, i)
			continue
		}
		if k.first >= 0 {
			if id == k.visible[k.first] {
				return i
			}
		} else if previous, ok := seen[id]; ok {
			return previous
		}
		seen[id] = i
	}
	if len(unseen) > 0 {
		return unseen[r.IntN(len(unseen))]
	}
	return r.IntN(len(a))
}
func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, recall]{Project: func(_ game.Context, _ Settings, s *state, p game.Participant, d bot.Difficulty, seed uint64) (recall, bool) {
		if s.Current() != p.MemberID || s.second >= 0 {
			return recall{}, false
		}
		return observe(s, d, seed), true
	}, Strategy: strategy{}})
}

package ludo

import (
	"math/rand/v2"
	"slices"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
)

const home = 57

var safeSquares = [...]int{0, 8, 13, 21, 26, 34, 39, 47}

type Settings struct {
	Mode         int `json:"mode"`
	Seconds      int `json:"turnSeconds"`
	CaptureBonus int `json:"captureBonus"`
	TripleSix    int `json:"tripleSix"`
	Safety       int `json:"safety"`
	Blockades    int `json:"blockades"`
	Ranking      int `json:"ranking"`
}

type Action struct {
	Roll  bool `json:"roll,omitempty"`
	Token *int `json:"token,omitempty"`
}
type state struct {
	session.Roster
	config      Settings
	random      *rand.Rand
	colors      []int
	tokens      [][]int
	places      []int
	die, streak int
	notice      string
}
type View struct {
	Colors []int   `json:"colors"`
	Tokens [][]int `json:"tokens"`
	Places []int   `json:"places"`
	Turn   string  `json:"turn"`
	Die    int     `json:"die"`
	Safe   []int   `json:"safe"`
	Legal  []int   `json:"legal"`
	Notice string  `json:"notice"`
}
type Rules struct{}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "ludo", Name: "Ludo", MinPlayers: 2, MaxPlayers: 4, ViewVersion: 1, AllowActiveSpectating: true, Options: []game.IntegerOption{
		session.Choice("mode", "Game mode", "Classic (four tokens)", "Quick (two tokens)"),
		{Key: "turnSeconds", Label: "Turn timer (seconds)", Min: 5, Max: 90, Default: 20},
		session.Choice("captureBonus", "Extra turn after capture", "On", "Off"),
		session.Choice("tripleSix", "Third consecutive six", "Pass turn", "Play"),
		session.Choice("safety", "Safe squares", "Starts and stars", "Starts only", "No safe squares"),
		session.Choice("blockades", "Blockades", "Off", "On"),
		session.Choice("ranking", "Results", "First winner", "Complete ranking"),
	}}
}
func (Rules) Settings(s Settings) (Settings, error) {
	if s.Seconds == 0 {
		s.Seconds = 20
	}
	if s.Mode < 0 || s.Mode > 1 || s.Seconds < 5 || s.Seconds > 90 || s.CaptureBonus < 0 || s.CaptureBonus > 1 || s.TripleSix < 0 || s.TripleSix > 1 ||
		s.Safety < 0 || s.Safety > 2 || s.Blockades < 0 || s.Blockades > 1 || s.Ranking < 0 || s.Ranking > 1 {
		return s, game.ErrInput
	}
	return s, nil
}
func (Rules) Start(g game.Setup, c Settings) (game.Opening[*state], error) {
	s := &state{Roster: session.New(g), config: c, random: bot.Random(g.Seed), tokens: make([][]int, len(g.Players)), places: make([]int, len(g.Players))}
	for i := range g.Players {
		color := i
		if len(g.Players) == 2 {
			color *= 2
		}
		s.colors = append(s.colors, color)
		for range 4 - c.Mode*2 {
			s.tokens[i] = append(s.tokens[i], -1)
		}
	}
	return game.Opening[*state]{State: s, Window: *session.Window(g.Now, c.Seconds), Duration: time.Hour}, nil
}
func (s *state) square(seat, position int) int { return (s.colors[seat]*13 + position) % 52 }
func (s *state) safe(square int) bool {
	return s.config.Safety == 0 && slices.Contains(safeSquares[:], square) || s.config.Safety == 1 && square%13 == 0
}
func (s *state) blocked(seat, square int) bool {
	if s.config.Blockades == 0 {
		return false
	}
	for i, tokens := range s.tokens {
		if i == seat {
			continue
		}
		count := 0
		for _, pos := range tokens {
			if pos >= 0 && pos < 52 && s.square(i, pos) == square {
				count++
			}
		}
		if count >= 2 {
			return true
		}
	}
	return false
}
func (s *state) destination(position int) int {
	if position < 0 {
		return 0
	}
	return position + s.die
}
func (s *state) legal() []int {
	legal := []int{}
	if s.die == 0 {
		return legal
	}
	for i, pos := range s.tokens[s.Seat] {
		dest := s.destination(pos)
		if pos < 0 && s.die != 6 || dest > home {
			continue
		}
		clearPath := true
		for next := pos + 1; next <= dest && next < 52; next++ {
			if s.blocked(s.Seat, s.square(s.Seat, next)) {
				clearPath = false
				break
			}
		}
		if clearPath {
			legal = append(legal, i)
		}
	}
	return legal
}
func (Rules) ValidateAction(_ game.Context, s *state, p game.Participant, a Action) error {
	if p.MemberID != s.Current() {
		return game.ErrRejected
	}
	if a.Roll && a.Token == nil && s.die == 0 {
		return nil
	}
	if !a.Roll && a.Token != nil && slices.Contains(s.legal(), *a.Token) {
		return nil
	}
	return game.ErrRejected
}
func (s *state) next(c game.Context, keep bool) game.Step[*state] {
	s.die = 0
	if !keep {
		s.streak = 0
		s.Next(c.Players, func(i int) bool { return s.places[i] == 0 })
	}
	return game.Step[*state]{State: s, Window: session.Window(c.Now, s.config.Seconds)}
}
func (s *state) capture(seat, dest int, apply bool) int {
	if dest >= 52 || s.safe(s.square(seat, dest)) {
		return 0
	}
	found := 0
	for i, tokens := range s.tokens {
		if i == seat {
			continue
		}
		for j, pos := range tokens {
			if pos >= 0 && pos < 52 && s.square(i, pos) == s.square(seat, dest) {
				found++
				if apply {
					s.tokens[i][j] = -1
					s.Points[i] -= pos + 1
				}
			}
		}
	}
	return found
}
func (Rules) ApplyAction(c game.Context, s *state, _ game.Participant, a Action) game.Step[*state] {
	s.notice = ""
	if a.Roll {
		s.die = 1 + s.random.IntN(6)
		if s.die == 6 {
			s.streak++
		} else {
			s.streak = 0
		}
		if s.streak == 3 && s.config.TripleSix == 0 {
			s.notice = "Three sixes. Turn passed."
			return s.next(c, false)
		}
		if len(s.legal()) == 0 {
			s.notice = "No legal token move."
			return s.next(c, s.die == 6)
		}
		return game.Step[*state]{State: s, Window: session.Window(c.Now, s.config.Seconds)}
	}
	i := *a.Token
	old := s.tokens[s.Seat][i]
	dest := s.destination(old)
	s.tokens[s.Seat][i] = dest
	s.Points[s.Seat] += dest - old
	captured := s.capture(s.Seat, dest, true)
	if captured > 0 {
		s.notice = "Capture"
	}
	if !slices.ContainsFunc(s.tokens[s.Seat], func(pos int) bool { return pos != home }) {
		place := 1 + slices.Max(s.places)
		s.places[s.Seat] = place
		s.Points[s.Seat] = 1000 - place*100
		unfinished := 0
		for i, p := range c.Players {
			if !p.Forfeited && s.places[i] == 0 {
				unfinished++
			}
		}
		if s.config.Ranking == 0 || unfinished <= 1 {
			return game.Step[*state]{State: s, Finish: session.Finish(game.Completed)}
		}
		return s.next(c, false)
	}
	return s.next(c, s.die == 6 || captured > 0 && s.config.CaptureBonus == 0)
}
func (Rules) OnEvent(c game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.Timeout {
		if e.Timer == game.MatchLimit {
			return game.Step[*state]{State: s, Finish: session.Finish(game.LimitReached)}
		}
		s.notice = "Turn expired"
		return s.next(c, false)
	}
	if e.Kind == game.Departed {
		if session.Remaining(c.Players) <= 1 {
			return game.Step[*state]{State: s, Finish: session.Finish(game.Forfeit)}
		}
		for i, p := range c.Players {
			if p.Forfeited {
				for j := range s.tokens[i] {
					if s.tokens[i][j] != home {
						s.tokens[i][j] = -1
					}
				}
			}
		}
		if e.Player.MemberID == s.Current() {
			return s.next(c, false)
		}
	}
	return game.Step[*state]{State: s}
}
func (Rules) SpectatorView(_ game.Context, s *state) View {
	v := View{Colors: s.colors, Tokens: s.tokens, Places: s.places, Turn: s.Current(), Die: s.die, Notice: s.notice}
	for _, sq := range safeSquares {
		if s.safe(sq) {
			v.Safe = append(v.Safe, sq)
		}
	}
	return v
}
func (r Rules) PlayerView(c game.Context, s *state, p game.Participant) View {
	v := r.SpectatorView(c, s)
	if s.Current() == p.MemberID {
		v.Legal = s.legal()
	}
	return v
}
func (Rules) Results(s *state) game.Scores { return s.Scores() }
func (Rules) Cleanup(*state)               {}

type candidate struct {
	action  Action
	utility int
}
type strategy struct{ session.BotLimits }

func (strategy) LegalActions(c []candidate) []Action {
	a := make([]Action, 0, len(c))
	for _, v := range c {
		a = append(a, v.action)
	}
	return a
}
func (strategy) Select(c []candidate, a []Action, d bot.Difficulty, rng *rand.Rand, _ *bot.Budget) int {
	if d == bot.Easy {
		return rng.IntN(len(a))
	}
	best := 0
	for i, v := range c {
		if v.utility > c[best].utility {
			best = i
		}
	}
	return best
}
func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, []candidate]{Project: func(_ game.Context, _ Settings, s *state, p game.Participant, d bot.Difficulty, _ uint64) ([]candidate, bool) {
		if p.MemberID != s.Current() {
			return nil, false
		}
		if s.die == 0 {
			return []candidate{{action: Action{Roll: true}}}, true
		}
		var c []candidate
		for _, i := range s.legal() {
			pos := s.tokens[s.Seat][i]
			dest := s.destination(pos)
			value := dest
			if pos < 0 {
				value += 30
			}
			if dest == home {
				value += 75
			}
			value += 100 * s.capture(s.Seat, dest, false)
			if d == bot.Hard || d == bot.Expert {
				if dest >= 52 || s.safe(s.square(s.Seat, dest)) {
					value += 18
				} else {
					for seat, tokens := range s.tokens {
						if seat == s.Seat {
							continue
						}
						for _, pos := range tokens {
							if pos >= 0 && pos < 52 {
								distance := (s.square(s.Seat, dest) - s.square(seat, pos) + 52) % 52
								if distance > 0 && distance <= 6 && pos+distance < 52 {
									value -= 8
									if d == bot.Expert {
										value -= 7
									}
								}
							}
						}
					}
				}
			}
			c = append(c, candidate{Action{Token: new(i)}, value})
		}
		return c, len(c) > 0
	}, Strategy: strategy{}})
}

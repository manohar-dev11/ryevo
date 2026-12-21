package chessgame

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/corentings/chess/v2"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/session"
)

type Settings struct {
	Clock     int `json:"clock"`
	Base      int `json:"baseSeconds"`
	Increment int `json:"increment"`
	Colors    int `json:"colors"`
	Assist    int `json:"assist"`
}
type Action struct {
	Move    string `json:"move,omitempty"`
	Control string `json:"control,omitempty"`
}
type state struct {
	session.Roster
	config    Settings
	board     *chess.Game
	remaining [2]time.Duration
	increment time.Duration
	turnAt    time.Time
	moves     []string
	uci       []string
	captures  []string
	last      string
	check     bool
	timed     bool
	offer     string
}
type View struct {
	Pieces   [64]string `json:"pieces"`
	White    string     `json:"white"`
	Turn     string     `json:"turn"`
	Legal    []string   `json:"legal,omitempty"`
	Moves    []string   `json:"moves"`
	UCI      []string   `json:"uci"`
	FEN      string     `json:"fen"`
	Captures []string   `json:"captures"`
	Last     string     `json:"last"`
	Check    bool       `json:"check"`
	Assist   bool       `json:"assist"`
	Clocks   []int64    `json:"clocks,omitempty"`
	Offer    string     `json:"offer,omitempty"`
	Claim    bool       `json:"claim,omitempty"`
	PGN      string     `json:"pgn"`
}
type Rules struct{}

const customClock = 7

var clockPresets = [][2]int{{0, 0}, {60, 0}, {180, 0}, {180, 2}, {300, 0}, {600, 0}, {900, 10}, {0, 0}, {120, 1}, {300, 3}, {1800, 0}, {1800, 20}, {3600, 0}}

func (Rules) Definition() game.Definition {
	return game.Definition{Key: "chess", Name: "Chess", MinPlayers: 2, MaxPlayers: 2, ViewVersion: 1, Options: []game.IntegerOption{
		session.Choice("clock", "Time control", "Unlimited", "Bullet 1+0", "Blitz 3+0", "Blitz 3+2", "Blitz 5+0", "Rapid 10+0", "Rapid 15+10", "Custom", "Bullet 2+1", "Blitz 5+3", "Rapid 30+0", "Classical 30+20", "Classical 60+0"),
		{Key: "baseSeconds", Label: "Custom base seconds", Min: 15, Max: 3600, Default: 300},
		{Key: "increment", Label: "Custom increment seconds", Min: 0, Max: 30},
		session.Choice("colors", "First seat color", "Random", "White", "Black"),
		session.Choice("assist", "Legal move highlights", "On", "Off"),
	}}
}
func (Rules) Settings(c Settings) (Settings, error) {
	if c.Base == 0 {
		c.Base = 300
	}
	if c.Clock < 0 || c.Clock >= len(clockPresets) || c.Base < 15 || c.Base > 3600 || c.Increment < 0 || c.Increment > 30 || c.Colors < 0 || c.Colors > 2 || c.Assist < 0 || c.Assist > 1 {
		return c, game.ErrInput
	}
	return c, nil
}
func (Rules) Start(g game.Setup, c Settings) (game.Opening[*state], error) {
	base, inc := c.Base, c.Increment
	if c.Clock != customClock {
		base, inc = clockPresets[c.Clock][0], clockPresets[c.Clock][1]
	}
	s := &state{Roster: session.New(g), config: c, board: chess.NewGame(), timed: base > 0, increment: time.Duration(inc) * time.Second, moves: []string{}, captures: []string{}}
	s.Seat = 0
	if c.Colors == 2 || c.Colors == 0 && g.Seed%2 == 1 {
		s.IDs[0], s.IDs[1] = s.IDs[1], s.IDs[0]
	}
	for i := range s.remaining {
		s.remaining[i] = time.Duration(base) * time.Second
	}
	return game.Opening[*state]{State: s, Window: *s.window(g.Now), Duration: 2 * time.Hour}, nil
}
func (s *state) window(now time.Time) *game.Window {
	s.turnAt = now
	w := &game.Window{Kind: game.Turn, Actions: true}
	if s.timed {
		w.Deadline = now.Add(s.remaining[s.Seat])
	}
	return w
}
func (s *state) find(uci string) (chess.Move, bool) {
	if len(uci) != 4 && len(uci) != 5 {
		return chess.Move{}, false
	}
	for _, move := range s.board.ValidMoves() {
		if move.String() == uci {
			return move, true
		}
	}
	return chess.Move{}, false
}
func (Rules) ValidateAction(_ game.Context, s *state, p game.Participant, a Action) error {
	if !slices.Contains(s.IDs, p.MemberID) || s.board.Outcome() != chess.NoOutcome {
		return game.ErrRejected
	}
	if a.Control == "" && s.Current() == p.MemberID {
		if _, ok := s.find(a.Move); ok {
			return nil
		}
	}
	if a.Move != "" && a.Control != "claim" {
		return game.ErrRejected
	}
	switch a.Control {
	case "resign":
		return nil
	case "offer":
		if s.offer == "" && s.Current() == p.MemberID {
			return nil
		}
	case "accept", "decline":
		if s.offer != "" && s.offer != p.MemberID {
			return nil
		}
	case "claim":
		if s.Current() == p.MemberID && s.canClaim(a.Move) {
			return nil
		}
	}
	return game.ErrRejected
}

// The announced move is evaluated on an isolated rules instance. A successful
// claim ends the game in its recorded position.
func (s *state) canClaim(proposed string) bool {
	if proposed == "" {
		return len(s.board.EligibleDraws()) > 1
	}
	move, ok := s.find(proposed)
	if !ok {
		return false
	}
	candidate := s.board.Clone()
	if candidate.Move(&move, nil) != nil {
		return false
	}
	return len(candidate.EligibleDraws()) > 1
}

func (s *state) finish(seat int, reason game.Reason) game.Step[*state] {
	outcome := game.Draw
	if seat >= 0 {
		s.Points[seat] = 1
		outcome = game.Win
	} else if s.board.Outcome() == chess.NoOutcome {
		_ = s.board.Draw(chess.DrawOffer)
	}
	return game.Step[*state]{State: s, Finish: &game.Finish{Outcome: outcome, Reason: reason}}
}
func (Rules) ApplyAction(c game.Context, s *state, p game.Participant, a Action) game.Step[*state] {
	switch a.Control {
	case "resign":
		s.board.Resign(s.color(p.MemberID))
		return s.finish(1-slices.Index(s.IDs, p.MemberID), game.Completed)
	case "offer":
		s.offer = p.MemberID
		return game.Step[*state]{State: s}
	case "accept":
		_ = s.board.Draw(chess.DrawOffer)
		return s.finish(-1, game.Completed)
	case "decline":
		s.offer = ""
		return game.Step[*state]{State: s}
	case "claim":
		if a.Move != "" {
			return s.finish(-1, game.Completed)
		}
		for _, reason := range s.board.EligibleDraws() {
			if reason != chess.DrawOffer && s.board.Draw(reason) == nil {
				return s.finish(-1, game.Completed)
			}
		}
	}
	move, ok := s.find(a.Move)
	if !ok {
		return game.Step[*state]{State: s}
	}
	pos := s.board.Position()
	notation := chess.AlgebraicNotation{}.Encode(pos, &move)
	if move.HasTag(chess.EnPassant) {
		s.captures = append(s.captures, chess.NewPiece(chess.Pawn, pos.Turn().Other()).String())
	} else if move.HasTag(chess.Capture) {
		s.captures = append(s.captures, pos.Board().Piece(move.S2()).String())
	}
	if err := s.board.Move(&move, nil); err != nil {
		return game.Step[*state]{State: s, Finish: &game.Finish{Outcome: game.Abandoned, Reason: game.EngineError}}
	}
	s.last, s.check = a.Move, move.HasTag(chess.Check)
	s.moves = append(s.moves, notation)
	s.uci = append(s.uci, a.Move)
	if s.offer != p.MemberID {
		s.offer = ""
	}
	switch s.board.Outcome() {
	case chess.WhiteWon:
		return s.finish(0, game.Completed)
	case chess.BlackWon:
		return s.finish(1, game.Completed)
	case chess.Draw:
		return s.finish(-1, game.Completed)
	}
	if len(s.moves) >= 512 {
		return s.finish(-1, game.LimitReached)
	}
	if s.timed {
		s.remaining[s.Seat] = max(0, s.remaining[s.Seat]-c.Now.Sub(s.turnAt)) + s.increment
	}
	s.Seat = 1 - s.Seat
	return game.Step[*state]{State: s, Window: s.window(c.Now)}
}
func (s *state) color(id string) chess.Color {
	if id == s.IDs[0] {
		return chess.White
	}
	return chess.Black
}
func (s *state) canMate(color chess.Color) bool {
	own, opponent, minors := 0, 0, 0
	bishops, complexes := 0, 0
	for sq, p := range s.board.Position().Board().SquareMap() {
		if p.Type() == chess.King {
			continue
		}
		if p.Color() != color {
			opponent++
		} else {
			own++
			switch p.Type() {
			case chess.Knight:
				minors++
			case chess.Bishop:
				minors++
				bishops++
				complexes |= 1 << ((int(sq)%8 + int(sq)/8) % 2)
			}
		}
	}
	return own > 0 && (opponent > 0 || own > minors || minors >= 2 && (bishops != minors || complexes == 3))
}
func (Rules) OnEvent(_ game.Context, s *state, e game.Event) game.Step[*state] {
	if e.Kind == game.Departed {
		s.board.Resign(s.color(e.Player.MemberID))
		return s.finish(1-slices.Index(s.IDs, e.Player.MemberID), game.Forfeit)
	}
	if e.Kind == game.Timeout {
		if e.Timer == game.MatchLimit {
			return s.finish(-1, game.LimitReached)
		}
		if s.canMate(s.color(s.IDs[1-s.Seat])) {
			s.board.Resign(s.color(s.Current()))
			return s.finish(1-s.Seat, game.LimitReached)
		}
		return s.finish(-1, game.LimitReached)
	}
	return game.Step[*state]{State: s}
}
func (Rules) SpectatorView(c game.Context, s *state) View {
	v := View{White: s.IDs[0], Turn: s.Current(), Moves: s.moves, UCI: s.uci, FEN: s.board.FEN(), Captures: s.captures, Last: s.last, Check: s.check, Assist: s.config.Assist == 0, Offer: s.offer, PGN: s.board.String()}
	for sq, p := range s.board.Position().Board().SquareMap() {
		v.Pieces[sq] = p.String()
	}
	if s.timed {
		v.Clocks = []int64{s.remaining[0].Milliseconds(), s.remaining[1].Milliseconds()}
		v.Clocks[s.Seat] = max(0, v.Clocks[s.Seat]-c.Now.Sub(s.turnAt).Milliseconds())
	}
	return v
}
func (r Rules) PlayerView(c game.Context, s *state, p game.Participant) View {
	v := r.SpectatorView(c, s)
	if p.MemberID == s.Current() {
		v.Claim = len(s.board.EligibleDraws()) > 1
		for _, move := range s.board.ValidMoves() {
			v.Legal = append(v.Legal, move.String())
		}
	}
	return v
}
func (Rules) Results(s *state) game.Scores {
	scores := s.Scores()
	scores.PGN = s.board.String()
	return scores
}
func (Rules) Cleanup(*state) {}

type strategy struct{ session.BotLimits }

func (strategy) Limits(level bot.Difficulty) bot.Limits {
	nodes := 32
	switch level {
	case bot.Easy:
		nodes = 1
	case bot.Hard:
		nodes = 128
	case bot.Expert:
		nodes = 256
	}
	return bot.Limits{Time: 8 * time.Millisecond, Nodes: nodes}
}

func (strategy) LegalActions(fen string) []Action {
	option, err := chess.FEN(fen)
	if err != nil {
		return nil
	}
	moves := chess.NewGame(option).ValidMoves()
	a := make([]Action, 0, len(moves))
	for _, m := range moves {
		a = append(a, Action{Move: m.String()})
	}
	return a
}
func material(pos *chess.Position, color chess.Color) int {
	values := [...]int{chess.Pawn: 100, chess.Knight: 320, chess.Bishop: 330, chess.Rook: 500, chess.Queen: 900, chess.King: 0}
	board := pos.Board()
	score := 0
	for sq := range 64 {
		p := board.Piece(chess.Square(sq))
		value := values[p.Type()]
		if value == 0 {
			continue
		}
		value += min(sq%8, 7-sq%8)*3 + min(sq/8, 7-sq/8)*3
		if p.Color() == color {
			score += value
		} else {
			score -= value
		}
	}
	return score
}
func (strategy) Select(fen string, actions []Action, d bot.Difficulty, rng *rand.Rand, b *bot.Budget) int {
	if d == bot.Easy {
		return rng.IntN(len(actions))
	}
	option, err := chess.FEN(fen)
	if err != nil {
		return 0
	}
	pos := chess.NewGame(option).Position()
	best, value := 0, -100000
	for i, move := range pos.ValidMoves() {
		if !b.Visit() {
			break
		}
		next := pos.Update(&move)
		score := material(next, pos.Turn())
		if move.HasTag(chess.Check) {
			score += 25
		}
		if d == bot.Hard || d == bot.Expert {
			worst := 100000
			for _, reply := range next.ValidMoves() {
				if !b.Visit() {
					return best
				}
				line := next.Update(&reply)
				estimate := material(line, pos.Turn())
				if d == bot.Expert {
					for j, response := range line.ValidMoves() {
						if j >= 6 {
							break
						}
						if !b.Visit() {
							return best
						}
						estimate = max(estimate, material(line.Update(&response), pos.Turn()))
					}
				}
				worst = min(worst, estimate)
			}
			if worst != 100000 {
				score = (score + 3*worst) / 4
			} else if next.Status() == chess.Checkmate {
				score = 50000
			}
		}
		score += rng.IntN(5)
		if score > value {
			best, value = i, score
		}
	}
	return min(best, len(actions)-1)
}
func (r Rules) Registration() game.Registration {
	return game.RegisterWithComputer(r, game.ComputerAdapter[Settings, *state, Action, string]{Project: func(_ game.Context, _ Settings, s *state, p game.Participant, _ bot.Difficulty, _ uint64) (string, bool) {
		return s.board.FEN(), s.Current() == p.MemberID
	}, Strategy: strategy{}})
}

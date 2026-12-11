package ramudusita

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func players(n int) []game.Participant {
	result := make([]game.Participant, n)
	for i := range result {
		result[i] = game.Participant{MemberID: string(rune('A' + i)), Name: string(rune('A' + i)), Connected: true}
	}
	return result
}

func TestTraditionalRosterAndRoundPoints(t *testing.T) {
	r := Rules{}
	points := map[Role]int{Ramudu: 1000, Sita: 1000, Lakshmanudu: 900, Hanumanthudu: 800, Bharathudu: 700, Sugrivudu: 600}
	for _, n := range []int{5, 6} {
		c := game.Context{Now: time.Unix(2000, 0), Players: players(n)}
		cfg, _ := r.Settings(Settings{})
		o, err := r.Start(game.Setup{Context: c, Seed: 41}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		s := o.State
		if got := slices.Sorted(slices.Values(s.deck)); !slices.Equal(got, roles[:n]) {
			t.Fatal(got)
		}
		if got := r.SpectatorView(c, s); got.OwnRole != 0 || got.Ramudu != "" || len(got.History) != 0 {
			t.Fatal("folded chits leaked")
		}
		for i, p := range c.Players {
			if r.PlayerView(c, s, p).OwnRole != 0 {
				t.Fatal("opened prematurely")
			}
			if err := r.ValidateAction(c, s, p, Action{Open: true}); err != nil {
				t.Fatal(err)
			}
			r.ApplyAction(c, s, p, Action{Open: true})
			if r.PlayerView(c, s, p).OwnRole != s.deck[i] {
				t.Fatal("own role missing")
			}
			if r.ValidateAction(c, s, p, Action{Open: true}) == nil {
				t.Fatal("reopened")
			}
		}
		r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Round})
		ramudu, sita := slices.Index(s.deck, Ramudu), slices.Index(s.deck, Sita)
		correct := Action{Guess: s.IDs[sita]}
		if r.ValidateAction(c, s, c.Players[ramudu], Action{Guess: s.IDs[ramudu]}) == nil || r.ValidateAction(c, s, c.Players[sita], correct) == nil {
			t.Fatal("unauthorized guess")
		}
		if err := r.ValidateAction(c, s, c.Players[ramudu], correct); err != nil {
			t.Fatal(err)
		}
		reveal := r.ApplyAction(c, s, c.Players[ramudu], correct)
		if reveal.Window.Kind != game.Reveal || r.ValidateAction(c, s, c.Players[ramudu], correct) == nil {
			t.Fatal("duplicate scoring")
		}
		for i, role := range s.deck {
			want := points[role]
			if role == Sita {
				want = 0
			}
			if s.Points[i] != want {
				t.Fatal(role, s.Points[i])
			}
		}
		previous := slices.Clone(s.Points)
		r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Reveal})
		r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Round})
		r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Round})
		for i, role := range s.deck {
			want := points[role]
			if role == Ramudu {
				want = 0
			}
			if s.Points[i] != previous[i]+want {
				t.Fatal("timeout", role, s.Points[i])
			}
		}
	}
}

func TestTargetAndCustomPoints(t *testing.T) {
	r := Rules{}
	c := game.Context{Now: time.Unix(2000, 0), Players: players(5)}
	cfg, err := r.Settings(Settings{Format: 3, Lakshmanudu: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Settings(Settings{Sugrivudu: new(-1)}); err == nil {
		t.Fatal("accepted negative score")
	}
	o, _ := r.Start(game.Setup{Context: c}, cfg)
	s := o.State
	for i := range s.Points {
		s.Points[i] = 4400
	}
	r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Round})
	s.reveal(c.Now, s.IDs[slices.Index(s.deck, Sita)])
	if s.Points[slices.Index(s.deck, Lakshmanudu)] != 4400 {
		t.Fatal(s.Points)
	}
	step := r.OnEvent(c, s, game.Event{Kind: game.Timeout, Timer: game.Reveal})
	if step.Finish == nil || step.Finish.Outcome != game.Scored {
		t.Fatal("target not reached")
	}
}

func TestHiddenRoleAndComputerWindow(t *testing.T) {
	now := time.Unix(2000, 0)
	r := Rules{}
	reg := r.Registration()
	roster := players(6)
	for i := range roster {
		roster[i].Computer = true
	}
	m, err := game.NewMatch(&reg, game.MatchSetup{ID: "m", RoomID: "r", Now: now, Players: roster})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Tick(now)
	deadline := m.Deadline()
	m.Tick(deadline)
	var view View
	if err = json.Unmarshal(m.View(deadline, "spectator").Projection, &view); err != nil {
		t.Fatal(err)
	}
	if view.Ramudu == "" || view.OwnRole != 0 || len(view.History) != 0 {
		t.Fatal("invalid public projection")
	}
	for _, p := range roster {
		plan, ok := m.PrepareComputer(deadline, p.MemberID, bot.Expert)
		if ok != (p.MemberID == view.Ramudu) {
			t.Fatal("incorrect acting seat")
		}
		if !ok {
			continue
		}
		action := plan.Decide(context.Background())
		turn, _ := m.ComputerTurn(p.MemberID)
		if err = m.Act(deadline, p.MemberID, turn.WindowID, turn.Sequence, action); err != nil {
			t.Fatal(err)
		}
		if err = m.Act(deadline, p.MemberID, turn.WindowID, turn.Sequence, action); err == nil {
			t.Fatal("repeated guess")
		}
	}
}

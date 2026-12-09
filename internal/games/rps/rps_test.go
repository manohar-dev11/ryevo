package rps

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func TestEveryChoiceCombination(t *testing.T) {
	expected := [3][3]int{{0, 2, 1}, {1, 0, 2}, {2, 1, 0}}
	for i, a := range choices {
		for j, b := range choices {
			if got := winner(a, b); got != expected[i][j] {
				t.Fatalf("%s against %s = %d", a, b, got)
			}
		}
	}
}

func matchFor(t *testing.T, bestOf int, computer bool) (*game.Match, time.Time) {
	t.Helper()
	now := time.Unix(1, 0)
	raw, _ := json.Marshal(Settings{BestOf: bestOf, ChoiceSeconds: 5, RevealMS: 500})
	m, err := game.NewMatch(game.MustRegistry(Rules{}.Registration()).Lookup("rock-paper-scissors"), game.MatchSetup{
		ID: "test-match", RoomID: "test-room", Now: now, Settings: raw, Players: []game.Participant{
			{MemberID: "a", Connected: true}, {MemberID: "b", Connected: true, Computer: computer},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.Tick(now)
	t.Cleanup(m.Close)
	return m, now
}

func lock(t *testing.T, m *game.Match, now time.Time, id string, choice Choice) {
	t.Helper()
	v := m.View(now, id)
	raw, _ := json.Marshal(Action{Choice: choice})
	if err := m.Act(now, id, v.WindowID, v.NextActionSequence, raw); err != nil {
		t.Fatal(err)
	}
}

func TestPrivateChoiceAndSimultaneousWindow(t *testing.T) {
	m, now := matchFor(t, 1, false)
	opening := m.View(now, "b")
	lock(t, m, now, "a", Rock)
	for _, id := range []string{"b", "watcher", ""} {
		raw := m.View(now, id).Projection
		for _, key := range []string{"rock", "ownChoice", "choices", "reveal"} {
			if bytes.Contains(raw, []byte(key)) {
				t.Fatalf("private %q in %q view: %s", key, id, raw)
			}
		}
	}
	own := []byte(`"ownChoice":"rock"`)
	if !bytes.Contains(m.View(now, "a").Projection, own) {
		t.Fatal("own lock absent")
	}
	paper := []byte(`{"choice":"paper"}`)
	if err := m.Act(now, "a", opening.WindowID, 2, paper); !errors.Is(err, game.ErrRejected) {
		t.Fatalf("duplicate = %v", err)
	}
	if err := m.Act(now, "watcher", opening.WindowID, 1, paper); !errors.Is(err, game.ErrSeat) {
		t.Fatalf("watcher action = %v", err)
	}
	m.PlayerEvent(now, "a", game.Disconnected)
	m.PlayerEvent(now, "a", game.Connected)
	if !bytes.Contains(m.View(now, "a").Projection, own) {
		t.Fatal("lock lost on reconnect")
	}
	if err := m.Act(now, "b", opening.WindowID, opening.NextActionSequence, paper); err != nil {
		t.Fatalf("simultaneous action: %v", err)
	}
	if raw := m.View(now, "watcher").Projection; !bytes.Contains(raw, []byte(`"choices":["rock","paper"]`)) {
		t.Fatalf("missing reveal: %s", raw)
	}
	m.Tick(m.Deadline())
	if r := m.View(now, "").Result; r.Outcome != game.Win || len(r.Winners) != 1 || r.Winners[0] != "b" {
		t.Fatalf("result=%+v", r)
	}
}

func TestSeriesTiesClinchAndTimeout(t *testing.T) {
	m, now := matchFor(t, 5, false)
	lock(t, m, now, "a", Rock)
	lock(t, m, now, "b", Rock)
	now = m.Deadline()
	m.Tick(now)
	lock(t, m, now, "a", Rock)
	current := m.View(now, "b")
	deadline := m.Deadline()
	if err := m.Act(deadline, "b", current.WindowID, current.NextActionSequence, []byte(`{"choice":"paper"}`)); !errors.Is(err, game.ErrStale) {
		t.Fatalf("late=%v", err)
	}
	m.Tick(deadline)
	now = m.Deadline()
	m.Tick(now)
	for _, choice := range []Choice{Scissors, Rock} {
		lock(t, m, now, "a", choice)
		lock(t, m, now, "b", Paper)
		now = m.Deadline()
		m.Tick(now)
	}
	if m.Phase() != game.Active {
		t.Fatal("opponent could still tie")
	}
	m.Tick(m.Deadline())
	m.Tick(m.Deadline())
	if r := m.View(now, "").Result; r == nil || r.Outcome != game.Win || r.Participants[0].Score != 2 || r.Participants[1].Score != 1 {
		t.Fatalf("result=%+v", r)
	}
	m, now = matchFor(t, 5, false)
	for range 3 {
		lock(t, m, now, "a", Rock)
		lock(t, m, now, "b", Scissors)
		now = m.Deadline()
		m.Tick(now)
	}
	if r := m.View(now, "").Result; r == nil || r.Outcome != game.Win || r.Participants[0].Score != 3 {
		t.Fatalf("early clinch=%+v", r)
	}
	m, now = matchFor(t, 1, false)
	m.Tick(m.Deadline())
	m.Tick(m.Deadline())
	if r := m.View(now, "").Result; r.Outcome != game.Draw || len(r.Winners) != 0 {
		t.Fatalf("double miss=%+v", r)
	}
}

func TestBotPlanIgnoresOpponentLock(t *testing.T) {
	for _, level := range bot.Levels() {
		m, now := matchFor(t, 3, true)
		lock(t, m, now, "a", Rock)
		lock(t, m, now, "b", Scissors)
		now = m.Deadline()
		m.Tick(now)
		before, ok := m.PrepareComputer(now, "b", level)
		if !ok {
			t.Fatalf("%s missing plan", level)
		}
		lock(t, m, now, "a", Paper)
		after, ok := m.PrepareComputer(now, "b", level)
		if !ok || !bytes.Equal(before.Decide(t.Context()), after.Decide(t.Context())) {
			t.Fatalf("%s plan changed after hidden lock", level)
		}
	}
}

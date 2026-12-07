package game_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ryevo/internal/game"
	"ryevo/internal/gametest"
)

var startTime = time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)

func players(n int) []game.Participant {
	roster := make([]game.Participant, n)
	for i := range roster {
		name := fmt.Sprintf("player-%d", i+1)
		roster[i] = game.Participant{MemberID: name, Name: name, Connected: true}
	}
	return roster
}

func match(t testing.TB, rule gametest.Rules, roster []game.Participant, settings string) *game.Match {
	t.Helper()
	registry := game.MustRegistry(game.Register(rule))
	m, err := game.NewMatch(registry.Lookup(rule.Definition().Key), game.MatchSetup{
		ID: "match-1", RoomID: "room-1", Now: startTime, Countdown: 2 * time.Second,
		Settings: json.RawMessage(settings), Players: roster,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRegistryAndConfiguration(t *testing.T) {
	entry := game.Register(gametest.Rules{})
	if _, err := game.NewRegistry(entry, entry); err == nil {
		t.Fatal("duplicate registration was accepted")
	}
	if _, err := game.NewRegistry(game.Registration{}); err == nil {
		t.Fatal("empty registration was accepted")
	}
	registry := gametest.Registry()
	if registry.Lookup("unknown") != nil || len(registry.Definitions()) != 2 {
		t.Fatal("invalid registry lookup or catalog")
	}
	definitions := registry.Definitions()
	definitions[0].Options[0].Default = -1
	module := registry.Lookup(gametest.Relay)
	if module.Definition().Options[0].Default != 12 {
		t.Fatal("catalog shares mutable registration metadata")
	}
	for _, input := range []string{`{"turnSeconds":0}`, `{"turnSeconds":"2"}`, `{"seed":5}`, `{}` + `{}`, `null`} {
		if _, err := module.Settings(json.RawMessage(input)); !errors.Is(err, game.ErrInput) {
			t.Errorf("invalid settings accepted: %q", input)
		}
	}
	for _, n := range []int{0, 1, 5} {
		if _, err := game.NewMatch(module, game.MatchSetup{
			ID: "match", RoomID: "room", Now: startTime, Players: players(n),
		}); !errors.Is(err, game.ErrInput) {
			t.Errorf("invalid roster size %d accepted", n)
		}
	}
	if _, err := game.NewMatch(nil, game.MatchSetup{ID: "match", RoomID: "room", Players: players(2)}); err == nil {
		t.Fatal("match started without a registered game")
	}
}

func TestTurnRoundPrivacyAndScoring(t *testing.T) {
	var cleanups atomic.Int32
	m := match(t, gametest.Rules{Cleaned: &cleanups}, players(2), `{"turnSeconds":4}`)
	now := startTime.Add(2 * time.Second)
	m.Tick(now.Add(-time.Nanosecond))
	starting := m.View(now, "spectator")
	if m.Phase() != game.Starting || starting.Timer == nil || starting.Timer.Kind != game.Countdown || starting.Projection != nil {
		t.Fatal("starting view must carry only the countdown and roster")
	}
	m.Tick(now)
	first, second := m.View(now, "player-1"), m.View(now, "player-2")
	watch := m.View(now, "spectator")
	if m.Phase() != game.Active || first.Timer == nil || first.Timer.Kind != game.Turn ||
		first.Timer.Deadline.Sub(now) != 4*time.Second {
		t.Fatal("game settings were not applied at initialization")
	}
	if !strings.Contains(string(first.Projection), "private-card-player-1") ||
		strings.Contains(string(first.Projection), "private-card-player-2") ||
		!strings.Contains(string(second.Projection), "private-card-player-2") ||
		strings.Contains(string(second.Projection), "private-card-player-1") ||
		strings.Contains(string(watch.Projection), "private") || strings.Contains(string(watch.Projection), "correctAnswer") ||
		watch.NextActionSequence != 0 {
		t.Fatal("game views disclose unauthorized information")
	}
	choose := json.RawMessage(`{"choice":3}`)
	if err := m.Act(now, "spectator", first.WindowID, 1, choose); !errors.Is(err, game.ErrSeat) {
		t.Fatalf("spectator action: %v", err)
	}
	if err := m.Act(now, "player-2", first.WindowID, 1, choose); !errors.Is(err, game.ErrRejected) {
		t.Fatalf("out-of-turn action: %v", err)
	}
	if err := m.Act(now, "player-1", first.WindowID, 1, json.RawMessage(`{"choice":1,"points":99}`)); !errors.Is(err, game.ErrInput) {
		t.Fatalf("invalid schema: %v", err)
	}
	if err := m.Act(now, "player-1", first.WindowID, 1, choose); err != nil {
		t.Fatal(err)
	}
	round := m.View(now, "player-1")
	if round.WindowID <= first.WindowID || round.Sequence <= first.Sequence || round.Timer.Kind != game.Round {
		t.Fatal("first turn did not open a new action window")
	}
	if err := m.Act(now, "player-2", first.WindowID, 1, choose); !errors.Is(err, game.ErrStale) {
		t.Fatalf("old turn accepted: %v", err)
	}
	if err := m.Act(now, "player-1", round.WindowID, 3, choose); !errors.Is(err, game.ErrStale) {
		t.Fatalf("out-of-order action accepted: %v", err)
	}
	if err := m.Act(now, "player-1", round.WindowID, 2, choose); err != nil {
		t.Fatal(err)
	}
	if err := m.Act(now, "player-1", round.WindowID, 2, choose); !errors.Is(err, game.ErrStale) {
		t.Fatalf("replayed seat sequence accepted: %v", err)
	}
	if err := m.Act(now, "player-1", round.WindowID, 3, choose); !errors.Is(err, game.ErrRejected) {
		t.Fatalf("second answer accepted: %v", err)
	}
	if p := string(m.View(now, "player-2").Projection); strings.Contains(p, "correctAnswer") || strings.Contains(p, `"choice"`) {
		t.Fatal("pending answer leaked to another player")
	}
	if err := m.Act(now, "player-2", round.WindowID, 1, choose); err != nil {
		t.Fatal(err)
	}
	reveal := m.View(now, "spectator")
	if reveal.Timer.Kind != game.Intermission || !strings.Contains(string(reveal.Projection), `"correctAnswer":3`) ||
		strings.Contains(string(reveal.Projection), `"choice"`) {
		t.Fatal("incorrect reveal projection")
	}
	m.Tick(reveal.Timer.Deadline)
	final := m.View(now, "spectator")
	result := final.Result
	if result == nil || result.MatchID != "match-1" || result.RoomID != "room-1" || result.GameID != gametest.Relay ||
		result.Outcome != game.Scored || result.Reason != game.Completed || len(result.Winners) != 1 ||
		result.Winners[0] != "player-1" || len(result.WinningTeams) != 1 || result.WinningTeams[0] != 1 ||
		result.Participants[0].Rank != 1 || result.Participants[0].Score != 5 || result.Participants[1].Rank != 2 ||
		!result.StartedAt.Equal(startTime) || !result.EndedAt.Equal(reveal.Timer.Deadline) ||
		final.Projection != nil || !m.Deadline().IsZero() {
		t.Fatalf("invalid terminal result: %+v", result)
	}
	m.Cancel(now)
	m.Tick(now.Add(time.Hour))
	m.Close()
	if m.View(now, "player-1").Result != result || cleanups.Load() != 1 {
		t.Fatal("result or resource cleanup was performed more than once")
	}
}

func TestDeadlinesPauseAndCancellation(t *testing.T) {
	t.Run("turn and round expire before accepting an action at the deadline", func(t *testing.T) {
		m := match(t, gametest.Rules{}, players(2), `{"turnSeconds":1}`)
		play := startTime.Add(2 * time.Second)
		m.Tick(play)
		turn := m.View(play, "player-1")
		if err := m.Act(turn.Timer.Deadline, "player-1", turn.WindowID, 1, json.RawMessage(`{"choice":1}`)); !errors.Is(err, game.ErrStale) {
			t.Fatalf("action at closed deadline: %v", err)
		}
		m.Tick(turn.Timer.Deadline)
		round := m.View(play, "player-1")
		m.Tick(round.Timer.Deadline)
		next := m.View(play, "player-1")
		if next.Timer.Kind != game.Intermission || next.NextActionSequence != 0 {
			t.Fatal("timeouts did not advance through turn and round")
		}
	})
	t.Run("paused duel retains its hard match deadline", func(t *testing.T) {
		m := match(t, gametest.Rules{Duel: true}, players(2), "")
		play := startTime.Add(2 * time.Second)
		m.Tick(play)
		m.PlayerEvent(play, "player-2", game.Disconnected)
		pause := m.View(play, "player-1")
		if pause.Timer != nil || pause.NextActionSequence != 0 || pause.EndsBy == nil || *pause.EndsBy != m.Deadline() {
			t.Fatal("disconnect did not pause the turn")
		}
		m.PlayerEvent(play.Add(time.Second), "player-2", game.Connected)
		if resume := m.View(play, "player-2"); resume.Timer == nil || !resume.Players[1].Connected || resume.WindowID <= pause.WindowID {
			t.Fatal("reconnect did not restore the turn")
		}
		m.PlayerEvent(play.Add(2*time.Second), "player-2", game.Disconnected)
		m.Tick(m.Deadline())
		if result := m.View(play, "watch").Result; result == nil || result.Reason != game.LimitReached {
			t.Fatal("hard duration did not end the paused match")
		}
	})
	t.Run("countdown cancellation never initializes the module", func(t *testing.T) {
		var cleanups atomic.Int32
		m := match(t, gametest.Rules{Cleaned: &cleanups}, players(2), "")
		m.Cancel(startTime)
		m.Tick(startTime.Add(time.Hour))
		result := m.View(startTime, "watch").Result
		if result == nil || result.Outcome != game.Abandoned || result.Reason != game.HostCancelled || cleanups.Load() != 0 {
			t.Fatal("countdown cancellation executed game rules")
		}
	})
}

func BenchmarkActionAndProjections(b *testing.B) {
	registry := gametest.Registry()
	roster := players(4)
	action := json.RawMessage(`{"choice":3}`)
	settings := json.RawMessage(`{"turnSeconds":12}`)
	b.ReportAllocs()
	for b.Loop() {
		m, err := game.NewMatch(registry.Lookup(gametest.Relay), game.MatchSetup{
			ID: "match", RoomID: "room", Now: startTime, Settings: settings, Players: roster,
		})
		if err != nil {
			b.Fatal(err)
		}
		m.Tick(startTime)
		if err := m.Act(startTime, roster[0].MemberID, 1, 1, action); err != nil {
			b.Fatal(err)
		}
		for _, player := range roster {
			_ = m.View(startTime, player.MemberID)
		}
		for range 12 {
			_ = m.View(startTime, "spectator")
		}
		m.Close()
	}
}

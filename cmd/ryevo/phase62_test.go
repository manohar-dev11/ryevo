package main

import (
	"context"
	"encoding/json"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"testing"
	"time"
)

func TestNewComputerGamesReachResults(t *testing.T) {
	for _, key := range []string{"word-chain", "memory-cards", "typing-race"} {
		for _, level := range bot.Levels() {
			t.Run(key+"/"+string(level), func(t *testing.T) {
				now := time.Unix(100, 0)
				players := []game.Participant{{MemberID: "a", Connected: true, Computer: true}, {MemberID: "b", Connected: true, Computer: true}}
				var config json.RawMessage
				if key == "typing-race" {
					config = json.RawMessage(`{"seconds":180}`)
				}
				m, err := game.NewMatch(productionGames().Lookup(key), game.MatchSetup{ID: "m", RoomID: "r", Countdown: 3 * time.Second, Now: now, Players: players, Settings: config})
				if err != nil {
					t.Fatal(err)
				}
				defer m.Close()
				if _, ok := m.PrepareComputer(now, "a", level); ok {
					t.Fatal("countdown action")
				}
				now = now.Add(3 * time.Second)
				m.Tick(now)
				count := 0
				for steps := 0; steps < 6000 && m.Phase() == game.Active; steps++ {
					for _, p := range players {
						if plan, ok := m.PrepareComputer(now, p.MemberID, level); ok {
							turn, _ := m.ComputerTurn(p.MemberID)
							a := plan.Decide(t.Context())
							if err := m.Act(now, p.MemberID, turn.WindowID, turn.Sequence, a); err != nil {
								t.Fatal(err)
							}
							count++
						}
					}
					now = now.Add(650 * time.Millisecond)
					m.Tick(now)
				}
				v := m.View(now, "")
				if v.Result == nil || v.Result.Outcome == game.Abandoned || count == 0 {
					t.Fatalf("no scored result after %d decisions", count)
				}
				if key == "typing-race" {
					for _, p := range v.Result.Participants {
						if p.Unranked {
							t.Fatal("computer flagged")
						}
					}
				}
			})
		}
	}
}
func BenchmarkPhase62Expert(b *testing.B) {
	for _, key := range []string{"word-chain", "memory-cards", "typing-race"} {
		b.Run(key, func(b *testing.B) {
			now := time.Now()
			m, err := game.NewMatch(productionGames().Lookup(key), game.MatchSetup{ID: "m", RoomID: "r", Now: now, Players: []game.Participant{{MemberID: "a", Connected: true, Computer: true}, {MemberID: "b", Connected: true}}})
			if err != nil {
				b.Fatal(err)
			}
			defer m.Close()
			m.Tick(now)
			b.ReportAllocs()
			for b.Loop() {
				plan, ok := m.PrepareComputer(now, "a", bot.Expert)
				if !ok {
					b.Fatal("missing plan")
				}
				plan.Decide(context.Background())
			}
		})
	}
}

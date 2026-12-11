package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func BenchmarkStrategicOpeningActions(b *testing.B) {
	for _, fixture := range []struct {
		key   string
		seats int
	}{{"chess", 2}, {"ludo", 4}, {"draw-and-guess", 3}, {"ramudu-sita", 6}} {
		b.Run(fixture.key, func(b *testing.B) {
			now := time.Now()
			players := make([]game.Participant, fixture.seats)
			for i := range players {
				players[i] = game.Participant{MemberID: string(rune('A' + i)), Name: "Fixture", Connected: true, Computer: true}
			}
			if fixture.key == "draw-and-guess" {
				players[1].Computer = false
			}
			m, err := game.NewMatch(game.MustRegistry(developmentRegistrations()...).Lookup(fixture.key), game.MatchSetup{ID: "m", RoomID: "r", Now: now, Players: players})
			if err != nil {
				b.Fatal(err)
			}
			defer m.Close()
			m.Tick(now)
			if fixture.key == "ramudu-sita" {
				now = m.Deadline()
				m.Tick(now)
			}
			var actor string
			for _, p := range players {
				if _, ok := m.PrepareComputer(now, p.MemberID, bot.Expert); ok {
					actor = p.MemberID
					break
				}
			}
			if actor == "" {
				b.Fatal("no computer plan")
			}
			data, err := json.Marshal(m.View(now, ""))
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				plan, ok := m.PrepareComputer(now, actor, bot.Expert)
				if !ok {
					b.Fatal("plan")
				}
				plan.Decide(context.Background())
			}
			b.ReportMetric(float64(len(data)), "bytes/view")
		})
	}
}

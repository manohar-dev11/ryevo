//go:build ryevo_computer_load

package lobby

import (
	"encoding/json"
	"fmt"
	"runtime"
	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/typing"
	"testing"
	"time"
)

// Sample a real owner with two scheduled racers and a spectating peer.
// Count JSON message payloads. TCP, TLS and compression are outside the fixture.
func TestTypingRoomTraffic(t *testing.T) {
	runtime.GC()
	base := runtime.NumGoroutine()
	h, host := setupMatchRoom(t, game.MustRegistry(typing.Rules{}.Registration()), "typing-race", "spectate")
	defer h.registry.Close()
	for i := range 2 {
		h.apply(host, "room.add_computer", bot.Settings{Name: fmt.Sprintf("Typer %d", i), Difficulty: bot.Expert, DelayMS: 50}, nil)
	}
	h.apply(host, "room.start_match", struct{}{}, nil)
	awaitSnapshot(t, host.peer, func(s *Snapshot) bool { return s.Phase == "active" })
	start := time.Now()
	cpu := userCPU()
	bytes, frames, largest, peak := 0, 0, 0, 0
	var heap uint64
	timer := time.NewTimer(4 * time.Second)
	defer timer.Stop()
measure:
	for {
		select {
		case <-timer.C:
			break measure
		case f := <-host.peer.Messages():
			data, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			bytes += len(data)
			frames++
			largest = max(largest, len(data))
			peak = max(peak, runtime.NumGoroutine())
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			heap = max(heap, m.HeapAlloc)
		}
	}
	elapsed := time.Since(start)
	cost := (userCPU() - cpu) * 100 / elapsed.Seconds()
	h.registry.Close()
	if frames < 2 || frames > 16 {
		t.Fatal("unexpected publication frequency", frames)
	}
	t.Logf("%d JSON frames, %d bytes, %.0f B/s, max %d B, %.2f%% Go user CPU/core, peak heap %.2f MiB, goroutines %d baseline / %d peak / %d after close", frames, bytes, float64(bytes)/elapsed.Seconds(), largest, cost, float64(heap)/(1<<20), base, peak, runtime.NumGoroutine())
}

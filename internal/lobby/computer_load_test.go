//go:build ryevo_computer_load

package lobby

import (
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/metrics"
	"slices"
	"sync"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/boards"
)

// This fixture exercises the real registry, owners and peer mailboxes entirely
// in-process. It creates no listener and has no external target.
func TestComputerRoomLoad(t *testing.T) {
	for _, scenario := range []struct {
		count  int
		budget time.Duration
	}{{0, 0}, {1, 0}, {4, 0}, {8, 0}, {8, bot.ProductionSearchPerSecond}} {
		count := scenario.count
		t.Run(fmt.Sprintf("%d computer rooms, search allowance %v per second", count, scenario.budget), func(t *testing.T) {
			runtime.GC()
			baseGoroutines := runtime.NumGoroutine()
			r := NewRegistry(Options{
				Games:     game.MustRegistry(boards.FourInARow().Registration()),
				Countdown: 400 * time.Millisecond, Grace: 150 * time.Millisecond, Idle: time.Second,
				ComputerSearchPerSecond: scenario.budget,
			})
			defer r.Close()
			results := make(chan []time.Duration, count)
			var hosts []matchGuest
			var observers sync.WaitGroup
			for i := range count {
				h, host := loadMatchRoom(t, r, fmt.Sprintf("Fixture host %d", i), "spectate")
				for range 2 {
					h.apply(host, "room.add_computer", bot.Settings{Difficulty: bot.Expert, DelayMS: 50}, nil)
				}
				h.apply(host, "room.start_match", struct{}{}, nil)
				hosts = append(hosts, host)
				observers.Go(func() { observeComputerMoves(host.peer, results) })
			}
			h, host := loadMatchRoom(t, r, "Human fixture host", "play")
			guest := h.join("Human fixture player", Player)
			h.ready(host)
			h.ready(guest)
			beforeCPU := userCPU()
			h.apply(host, "room.start_match", struct{}{}, nil)
			started := awaitSnapshot(t, host.peer, func(s *Snapshot) bool { return s.Phase == "active" })
			measuredFrom := time.Now()
			match := started.Room.Match
			h.drain()
			var human, computer []time.Duration
			var heap uint64
			peakGoroutines := baseGoroutines
			// Every prefix of these alternating moves is legal and nonterminal.
			moves := []int{2, 0, 0, 0, 0, 0, 0, 2, 3, 1, 1, 1, 1, 1, 1, 3, 6, 4, 4, 4, 4, 4, 4, 6, 2, 5, 5, 5, 5, 5, 5, 2}
			for _, column := range moves {
				var board boards.Board
				if err := json.Unmarshal(match.Projection, &board); err != nil || board.TurnMemberID == "" {
					t.Fatalf("human game stopped early: %v", err)
				}
				player := host
				if guest.id == board.TurnMemberID {
					player = guest
				}
				match = h.view(player).Room.Match
				raw, err := json.Marshal(boards.Action{Column: &column})
				if err != nil {
					t.Fatal(err)
				}
				cmd := h.command(player, "game.act", gameAction{match.ID, match.WindowID, match.NextActionSequence, raw})
				start := time.Now()
				if err := h.owner.Apply(t.Context(), player.who, player.peer, cmd); err != nil {
					t.Fatal(err)
				}
				human = append(human, time.Since(start))
				h.drain()
				match = h.view(player).Room.Match
				var mem runtime.MemStats
				runtime.ReadMemStats(&mem)
				heap = max(heap, mem.HeapAlloc)
				peakGoroutines = max(peakGoroutines, runtime.NumGoroutine())
				time.Sleep(35 * time.Millisecond)
			}
			for range count {
				select {
				case sample := <-results:
					if len(sample) < 7 {
						t.Fatalf("observed only %d decisions in a computer match", len(sample))
					}
					computer = append(computer, sample...)
				case <-time.After(2 * time.Second):
					t.Fatal("missing computer turns")
				}
			}
			runtime.GC()
			oneCore := (userCPU() - beforeCPU) / time.Since(measuredFrom).Seconds() * 100
			t.Logf("human n=%d %s, computer n=%d %s, Go user CPU=%.1f%% of one core, sampled peak heap=%.2f MiB, peak goroutines=%d (base %d)",
				len(human), measureDecisionLatency(human), len(computer), measureDecisionLatency(computer), oneCore, float64(heap)/(1<<20), peakGoroutines, baseGoroutines)
			cleanup := time.Now()
			for _, g := range append(hosts, host, guest) {
				g.peer.Stop(CloseRetry, "Fixture completed")
			}
			observers.Wait()
			for time.Since(cleanup) < 2*time.Second {
				r.mu.Lock()
				left := len(r.rooms)
				r.mu.Unlock()
				if left == 0 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			r.mu.Lock()
			remaining := len(r.rooms)
			r.mu.Unlock()
			if remaining != 0 {
				t.Fatalf("%d rooms retained after disconnect", remaining)
			}
			r.Close()
			t.Logf("disconnect to registry cleanup=%v, remaining goroutines=%d", time.Since(cleanup).Round(time.Millisecond), runtime.NumGoroutine())
		})
	}
}

func loadMatchRoom(t *testing.T, r *Registry, name, mode string) (*matchRoom, matchGuest) {
	t.Helper()
	h := &matchRoom{t: t, registry: r}
	host := matchGuest{who: identity(name), peer: NewPeer()}
	admission, created, err := r.Create(t.Context(), host.who, "load", CreateOptions{GameKey: "connect-four", HostMode: mode})
	if err != nil || !created {
		t.Fatalf("create fixture: %v", err)
	}
	h.admission, host.id, h.owner = admission, admission.MemberID, r.Lookup(admission.RoomID)
	h.attach(host)
	return h, host
}

func observeComputerMoves(peer *Peer, reports chan<- []time.Duration) {
	var sample []time.Duration
	var opened time.Time
	played := -1
	for {
		select {
		case <-peer.Done():
			return
		case frame := <-peer.Messages():
			if sample == nil && played >= 0 {
				// Continue draining after reporting to preserve normal backpressure.
				continue
			}
			if frame.Room == nil || frame.Room.Match == nil || frame.Time == nil {
				continue
			}
			var board boards.Board
			if frame.Room.Phase == "active" && json.Unmarshal(frame.Room.Match.Projection, &board) == nil && board.Played > played {
				if played >= 0 {
					sample = append(sample, frame.Time.Sub(opened))
				}
				played, opened = board.Played, *frame.Time
				if sample == nil {
					sample = make([]time.Duration, 0, 12)
				}
			}
			if len(sample) == 12 || frame.Room.Phase == "results" {
				reports <- sample
				sample = nil
			}
		}
	}
}

func userCPU() float64 {
	samples := []metrics.Sample{{Name: "/cpu/classes/user:cpu-seconds"}}
	metrics.Read(samples)
	return samples[0].Value.Float64()
}

func measureDecisionLatency(samples []time.Duration) string {
	if len(samples) == 0 {
		return "n/a"
	}
	slices.Sort(samples)
	var total time.Duration
	for _, duration := range samples {
		total += duration
	}
	mean, p95, maximum := total/time.Duration(len(samples)), samples[(len(samples)*95+99)/100-1], samples[len(samples)-1]
	return fmt.Sprintf("mean/p95/max %.3f/%.3f/%.3f ms", mean.Seconds()*1000, p95.Seconds()*1000, maximum.Seconds()*1000)
}

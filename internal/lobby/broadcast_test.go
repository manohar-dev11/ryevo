package lobby

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"ryevo/internal/game"
	"ryevo/internal/games/boards"
	"ryevo/internal/guest"
)

func broadcastRoom(t testing.TB) (*state, time.Time) {
	t.Helper()
	now := time.Now()
	options := Options{
		Countdown: time.Millisecond,
		Games:     game.MustRegistry(game.Register(boards.TicTacToe())),
	}
	settings, err := options.configure(Settings{GameKey: "tic-tac-toe", PlayerLimit: 2, SpectatorLimit: 8})
	if err != nil {
		t.Fatal(err)
	}
	s := &state{owner: &room{id: "benchmark"}, options: options, settings: settings, members: make(map[string]*member)}
	for i := range 10 {
		who := guest.Session{ID: fmt.Sprint(i), DisplayName: fmt.Sprintf("Guest %d", i), ExpiresAt: now.Add(time.Hour)}
		role := Spectator
		if i < 2 {
			role = Player
		}
		m := s.admit(who, role, now)
		m.peer, m.ready = NewPeer(), role == Player
		if i == 0 {
			s.host = m.id
		}
	}
	if err := s.start(now, false); err != nil {
		t.Fatal(err)
	}
	at := now.Add(time.Second)
	s.match.Tick(at)
	return s, at
}

func TestBroadcastSharesOnlyThePublicMatchView(t *testing.T) {
	s, at := broadcastRoom(t)
	s.publish(at)
	var public *game.View
	for _, m := range s.members {
		frame := <-m.peer.Messages()
		match := frame.Room.Match
		var projection map[string]json.RawMessage
		if frame.Room.ViewerID != m.id || json.Unmarshal(match.Projection, &projection) != nil {
			t.Fatal("invalid recipient snapshot")
		}
		if s.match.HasSeat(m.id) {
			if projection["mark"] == nil || match.NextActionSequence == 0 {
				t.Fatal("an eligible player lost their seat view")
			}
			continue
		}
		if projection["mark"] != nil || match.NextActionSequence != 0 {
			t.Fatal("spectator received private seat data")
		}
		if public != nil && match != public {
			t.Fatal("equivalent public match views were rebuilt")
		}
		public = match
	}
}

func BenchmarkRoomBroadcast(b *testing.B) {
	s, at := broadcastRoom(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.publish(at)
		for _, m := range s.members {
			<-m.peer.Messages()
		}
	}
}

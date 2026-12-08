package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ryevo/internal/guest"
)

func identity(name string) guest.Session {
	return guest.Session{ID: name, DisplayName: name, ExpiresAt: time.Now().Add(time.Hour)}
}

func create(t *testing.T, registry *Registry, host guest.Session, mode string) Admission {
	t.Helper()
	admission, created, err := registry.Create(context.Background(), host, "create", CreateOptions{GameKey: "tic-tac-toe", HostMode: mode})
	if err != nil || !created {
		t.Fatalf("create = %v, %v, %v", admission, created, err)
	}
	return admission
}

func awaitSnapshot(t *testing.T, peer *Peer, condition func(*Snapshot) bool) Frame {
	t.Helper()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case frame := <-peer.Messages():
			if frame.Room != nil && condition(frame.Room) {
				return frame
			}
		case <-timeout:
			t.Fatal("room snapshot not received")
		}
	}
}

func TestConcurrentAdmissionAndCapacity(t *testing.T) {
	registry := NewRegistry(Options{Grace: time.Minute, Idle: time.Hour})
	defer registry.Close()
	ctx := context.Background()
	host := identity("Host")
	room := create(t, registry, host, "spectate")
	if room.Role != Spectator {
		t.Fatal("spectating host consumed a player seat")
	}
	if recovered, newRoom, err := registry.Create(ctx, host, "create", CreateOptions{GameKey: "tic-tac-toe", HostMode: "spectate"}); err != nil || newRoom || recovered.RoomID != room.RoomID {
		t.Fatal("room creation retry did not reuse the original room")
	}
	if _, err := registry.Join(ctx, identity("Unknown"), JoinOptions{RoomCode: "ZZZZZZZZZZ", Role: Player}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("invalid invitation admitted a guest")
	}
	var wg sync.WaitGroup
	var admitted atomic.Int32
	for i := range 12 {
		wg.Go(func() {
			_, err := registry.Join(ctx, identity(fmt.Sprintf("Player %d", i)), JoinOptions{RoomCode: room.Invite.Code, Role: Player})
			if err == nil {
				admitted.Add(1)
			} else if !errors.Is(err, ErrFull) {
				t.Errorf("join: %v", err)
			}
		})
	}
	wg.Wait()
	if admitted.Load() != 2 {
		t.Fatalf("admitted %d players, want 2", admitted.Load())
	}
	if _, err := registry.Join(ctx, identity("Watcher"), JoinOptions{RoomCode: room.Invite.Code, Role: Spectator}); err != nil {
		t.Fatal(err)
	}
}

func TestReconnectionSupersessionAndExpiry(t *testing.T) {
	var elapsed atomic.Int64
	start := time.Now()
	registry := NewRegistry(Options{Grace: time.Second, Idle: 2 * time.Second, Now: func() time.Time { return start.Add(time.Duration(elapsed.Load())) }})
	defer registry.Close()
	ctx := context.Background()
	host, player := identity("Host"), identity("Player")
	admission := create(t, registry, host, "play")
	joined, err := registry.Join(ctx, player, JoinOptions{RoomCode: admission.Invite.Code, Role: Player})
	if err != nil {
		t.Fatal(err)
	}
	owner := registry.Lookup(admission.RoomID)
	first, second := NewPeer(), NewPeer()
	if err = owner.Attach(ctx, host, first); err != nil {
		t.Fatal(err)
	}
	if err = owner.Attach(ctx, player, second); err != nil {
		t.Fatal(err)
	}
	replacement := NewPeer()
	if err = owner.Attach(ctx, host, replacement); err != nil {
		t.Fatal(err)
	}
	if first.Termination().Code != CloseReplaced {
		t.Fatal("old socket not superseded")
	}
	current := awaitSnapshot(t, replacement, func(s *Snapshot) bool { return s.ViewerID == admission.MemberID })
	if err = owner.Apply(ctx, host, first, Command{Revision: current.Revision, Stream: current.Stream}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("stale socket retained authority")
	}
	replacement.Stop(CloseRetry, "network lost")
	if _, err = owner.Membership(ctx, host); err != nil {
		t.Fatal(err)
	}
	elapsed.Add(int64(500 * time.Millisecond))
	recovered := NewPeer()
	if err = owner.Attach(ctx, host, recovered); err != nil {
		t.Fatal(err)
	}
	awaitSnapshot(t, recovered, func(s *Snapshot) bool { return s.HostID == admission.MemberID && s.ViewerID == admission.MemberID })
	recovered.Stop(CloseRetry, "network lost again")
	if _, err = owner.Membership(ctx, host); err != nil {
		t.Fatal(err)
	}
	elapsed.Add(int64(time.Second))
	if _, err = owner.Membership(ctx, host); !errors.Is(err, ErrUnavailable) {
		t.Fatal("reservation did not expire")
	}
	awaitSnapshot(t, second, func(s *Snapshot) bool { return s.HostID == joined.MemberID && len(s.Members) == 1 })
	second.Stop(CloseRetry, "network lost")
	if _, err = owner.Membership(ctx, player); err != nil {
		t.Fatal(err)
	}
	elapsed.Add(int64(2 * time.Second))
	if _, err = registry.Join(ctx, identity("Late"), JoinOptions{RoomCode: admission.Invite.Code, Role: Spectator}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("expired room accepted an admission")
	}
}

func TestSlowPeerAndSessionExpiry(t *testing.T) {
	var elapsed atomic.Int64
	start := time.Now()
	registry := NewRegistry(Options{Grace: time.Minute, Idle: time.Hour, Now: func() time.Time { return start.Add(time.Duration(elapsed.Load())) }})
	defer registry.Close()
	ctx := context.Background()
	host, player := identity("Slow"), identity("Fast")
	player.ExpiresAt = start.Add(time.Minute)
	admission := create(t, registry, host, "spectate")
	if _, err := registry.Join(ctx, player, JoinOptions{RoomCode: admission.Invite.Code, Role: Player}); err != nil {
		t.Fatal(err)
	}
	owner := registry.Lookup(admission.RoomID)
	slow, fast := NewPeer(), NewPeer()
	if err := owner.Attach(ctx, host, slow); err != nil {
		t.Fatal(err)
	}
	if err := owner.Attach(ctx, player, fast); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8 && !slow.stopped(); i++ {
		if err := owner.Apply(ctx, host, slow, Command{Type: "sync.request"}); err != nil {
			t.Fatal(err)
		}
	}
	if !slow.stopped() || slow.Termination().Code != CloseRetry {
		t.Fatal("slow peer was not disconnected")
	}
	latest := awaitSnapshot(t, fast, func(s *Snapshot) bool { return s.Members[0].Presence == "reconnecting" })
	if err := owner.Apply(ctx, player, fast, Command{Type: "room.set_ready", RequestID: "ready", Stream: latest.Stream, Revision: latest.Revision, Payload: json.RawMessage(`{"ready":true}`)}); err != nil {
		t.Fatal(err)
	}
	awaitSnapshot(t, fast, func(s *Snapshot) bool { return s.Members[1].Ready })
	elapsed.Add(int64(time.Minute))
	if _, err := owner.Membership(ctx, player); !errors.Is(err, ErrUnavailable) || fast.Termination().Code != CloseSession {
		t.Fatal("expired session retained a room connection")
	}
}

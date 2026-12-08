package lobby

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"ryevo/internal/game"
	"ryevo/internal/gametest"
	"ryevo/internal/guest"
)

type matchGuest struct {
	who  guest.Session
	id   string
	peer *Peer
}

type matchRoom struct {
	t         *testing.T
	registry  *Registry
	owner     *room
	admission Admission
	peers     []*Peer
	request   int
}

func setupMatchRoom(t *testing.T, games *game.Registry, key, hostMode string) (*matchRoom, matchGuest) {
	t.Helper()
	return newMatchRoom(t, games, CreateOptions{GameKey: key, HostMode: hostMode})
}

func newMatchRoom(t *testing.T, games *game.Registry, options CreateOptions) (*matchRoom, matchGuest) {
	t.Helper()
	h := &matchRoom{t: t, registry: NewRegistry(Options{
		Games: games, Countdown: time.Second, Grace: 5 * time.Second, Idle: time.Minute,
	})}
	deferOnFailure := true
	defer func() {
		if deferOnFailure {
			h.registry.Close()
		}
	}()
	host := matchGuest{who: identity("Host"), peer: NewPeer()}
	admission, created, err := h.registry.Create(t.Context(), host.who, "create", options)
	if err != nil || !created {
		t.Fatalf("create game room: %v", err)
	}
	h.admission, host.id = admission, admission.MemberID
	h.owner = h.registry.Lookup(admission.RoomID)
	h.attach(host)
	deferOnFailure = false
	return h, host
}

func (h *matchRoom) attach(g matchGuest) {
	h.t.Helper()
	if err := h.owner.Attach(h.t.Context(), g.who, g.peer); err != nil {
		h.t.Fatalf("attach: %v", err)
	}
	h.peers = append(h.peers, g.peer)
}

func (h *matchRoom) join(name, role string) matchGuest {
	h.t.Helper()
	g := matchGuest{who: identity(name), peer: NewPeer()}
	admission, err := h.registry.Join(h.t.Context(), g.who, JoinOptions{RoomCode: h.admission.Invite.Code, Role: role})
	if err != nil {
		h.t.Fatalf("join: %v", err)
	}
	g.id = admission.MemberID
	h.attach(g)
	h.drain()
	return g
}

func (h *matchRoom) drain() {
	for _, p := range h.peers {
		for len(p.Messages()) > 0 {
			<-p.Messages()
		}
	}
}

func (h *matchRoom) view(g matchGuest) Frame {
	h.t.Helper()
	frame, err := call(h.t.Context(), h.owner, func(s *state, now time.Time) (Frame, error) {
		return s.snapshot(s.members[g.who.ID], now, s.memberViews(), nil), nil
	})
	if err != nil {
		h.t.Fatalf("read snapshot: %v", err)
	}
	return frame
}

func (h *matchRoom) command(g matchGuest, kind string, input any) Command {
	h.t.Helper()
	current := h.view(g)
	body, err := json.Marshal(input)
	if err != nil {
		h.t.Fatal(err)
	}
	h.request++
	return Command{Version: 1, Type: kind, RequestID: fmt.Sprintf("req-%d", h.request), Stream: current.Stream, Revision: current.Revision, Payload: body}
}

func (h *matchRoom) apply(g matchGuest, kind string, input any, want error) {
	h.t.Helper()
	cmd := h.command(g, kind, input)
	if err := h.owner.Apply(h.t.Context(), g.who, g.peer, cmd); !errors.Is(err, want) {
		h.t.Fatalf("%s: got %v, want %v", kind, err, want)
	}
	h.drain()
}

func (h *matchRoom) ready(g matchGuest) {
	h.apply(g, "room.set_ready", map[string]bool{"ready": true}, nil)
}

func action(match *game.View, sequence uint64) gameAction {
	return gameAction{MatchID: match.ID, WindowID: match.WindowID, ActionSequence: sequence, Action: json.RawMessage(`{"choice":3}`)}
}

func TestMatchLifecycleAndSimultaneousRoomActions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, host := setupMatchRoom(t, gametest.Registry(), gametest.Relay, "spectate")
		defer h.registry.Close()
		empty := struct{}{}
		h.apply(host, "room.select_game", map[string]string{"gameKey": "missing"}, ErrInvalid)
		a := h.join("A", Player)
		h.apply(a, "room.start_match", empty, ErrForbidden)
		h.ready(a)
		h.apply(host, "room.start_match", empty, ErrRoster)
		b := h.join("B", Player)
		h.apply(host, "room.set_settings", Settings{
			GameKey: gametest.Relay, PlayerLimit: 4, SpectatorLimit: 8, GameOptions: json.RawMessage(`{"turnSeconds":2}`),
		}, nil)
		h.ready(a)
		h.apply(host, "room.start_match", empty, ErrRoster)
		h.ready(b)
		h.apply(host, "room.start_match", empty, nil)
		start := h.view(host)
		if start.Room.Phase != "starting" || start.Room.Match == nil || len(start.Room.Match.Players) != 2 ||
			start.Room.HostID != host.id || start.Room.Match.Projection != nil {
			t.Fatal("spectating host did not get the expected countdown view")
		}
		time.Sleep(time.Second)
		turn := awaitSnapshot(t, host.peer, func(s *Snapshot) bool { return s.Phase == "active" })
		if turn.Room.Match.Timer.Kind != game.Turn || turn.Room.Match.Timer.Deadline.Sub(*turn.Time) != 2*time.Second {
			t.Fatal("owner timer did not initialize the configured game")
		}
		watch := h.join("Late guest", Player)
		view := h.view(watch)
		if view.Room.Phase != "active" || view.Room.Members[3].Role != Spectator || view.Room.Match.NextActionSequence != 0 {
			t.Fatal("late admission took an active player seat")
		}
		h.apply(host, "game.act", action(turn.Room.Match, 1), ErrForbidden)
		h.apply(watch, "game.act", action(turn.Room.Match, 1), ErrForbidden)
		h.apply(host, "room.set_host_mode", map[string]string{"hostMode": "play"}, ErrPhase)
		h.apply(host, "room.select_game", map[string]string{"gameKey": gametest.Duel}, ErrPhase)
		h.apply(a, "game.act", action(turn.Room.Match, 1), nil)
		round := h.view(a).Room.Match
		first := h.command(a, "game.act", action(round, 2))
		second := h.command(b, "game.act", action(round, 1))
		if first.Revision != second.Revision {
			t.Fatal("both actions should originate from the same room revision")
		}
		var wg sync.WaitGroup
		wg.Go(func() {
			if err := h.owner.Apply(t.Context(), a.who, a.peer, first); err != nil {
				t.Errorf("first simultaneous action: %v", err)
			}
		})
		wg.Go(func() {
			if err := h.owner.Apply(t.Context(), b.who, b.peer, second); err != nil {
				t.Errorf("second simultaneous action: %v", err)
			}
		})
		wg.Wait()
		h.drain()
		reveal := h.view(host).Room.Match
		if reveal.Timer.Kind != game.Intermission || !strings.Contains(string(reveal.Projection), "correctAnswer") {
			t.Fatal("independent actions did not reach the shared reveal")
		}
		if err := h.owner.Apply(t.Context(), a.who, a.peer, first); err != nil {
			t.Fatal("accepted action retry failed")
		}
		if receipt := <-a.peer.Messages(); !receipt.Duplicate || receipt.RequestID != first.RequestID {
			t.Fatal("action retry did not return a duplicate receipt")
		}
		clash := first
		clash.Payload = json.RawMessage(strings.Replace(string(clash.Payload), `"choice":3`, `"choice":2`, 1))
		if err := h.owner.Apply(t.Context(), a.who, a.peer, clash); !errors.Is(err, ErrConflict) {
			t.Fatalf("request ID conflict: %v", err)
		}
		time.Sleep(2 * time.Second)
		result := awaitSnapshot(t, host.peer, func(s *Snapshot) bool { return s.Phase == "results" }).Room.Match
		if result.Result == nil || result.Result.Outcome != game.Scored || result.Result.Participants[0].Score != 5 ||
			result.Sequence != reveal.Sequence+1 || result.Projection != nil {
			t.Fatal("terminal callback or duplicate action generated an inconsistent result")
		}
		h.apply(host, "room.rematch", map[string]string{"matchId": result.ID}, ErrRoster)
		h.ready(a)
		h.ready(b)
		h.apply(host, "room.rematch", map[string]string{"matchId": result.ID}, nil)
		replay := h.view(host).Room.Match
		if replay.ID == result.ID {
			t.Fatal("rematch reused a completed match ID")
		}
		if err := h.owner.Apply(t.Context(), a.who, a.peer, first); !errors.Is(err, ErrMatch) {
			t.Fatalf("old match retry: %v", err)
		}
		time.Sleep(250 * time.Millisecond)
		h.apply(host, "room.end_match", map[string]string{"matchId": replay.ID}, nil)
		if final := h.view(host).Room.Match.Result; final.Reason != game.HostCancelled || final.Outcome != game.Abandoned {
			t.Fatal("cancelled countdown did not record abandonment")
		}
		h.apply(host, "room.return_to_lobby", map[string]string{"matchId": replay.ID}, nil)
		c := h.join("C", Player)
		h.apply(host, "room.select_game", map[string]string{"gameKey": gametest.Duel}, nil)
		lobby := h.view(c).Room
		if lobby.Phase != "lobby" || lobby.ID != h.admission.RoomID || lobby.Match != nil || lobby.Members[4].Role != Spectator {
			t.Fatal("switching games did not keep the room and move the overflow seat")
		}
		h.ready(a)
		h.ready(b)
		h.apply(host, "room.start_match", empty, nil)
		time.Sleep(750 * time.Millisecond) // The cancelled countdown would have expired here.
		if current := h.view(host).Room; current.Phase != "starting" || current.Match.GameKey != gametest.Duel {
			t.Fatal("old deadline advanced the new match")
		}
		time.Sleep(250 * time.Millisecond)
		if current := h.view(a).Room; current.Phase != "active" || current.Match.ID == replay.ID {
			t.Fatal("new game did not start in the existing room")
		}
	})
}

func TestMatchReconnectForfeitAndHostSuccession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, host := setupMatchRoom(t, gametest.Registry(), gametest.Duel, "play")
		defer h.registry.Close()
		watch := h.join("Watcher", Spectator)
		opponent := h.join("Opponent", Player)
		h.ready(host)
		h.ready(opponent)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		match := h.view(host).Room.Match
		h.drain()
		h.apply(opponent, "room.set_role", map[string]string{"role": Spectator}, ErrPhase)
		host.peer.Stop(CloseRetry, "transport interrupted")
		paused := awaitSnapshot(t, opponent.peer, func(s *Snapshot) bool {
			return s.Match != nil && s.Match.Timer == nil
		}).Room
		if paused.HostID != host.id || paused.Match.Players[0].Connected {
			t.Fatal("disconnection did not reserve the host and pause the game")
		}
		time.Sleep(time.Second)
		old := host.peer
		host.peer = NewPeer()
		h.attach(host)
		recovered := awaitSnapshot(t, host.peer, func(s *Snapshot) bool { return s.Phase == "active" }).Room
		if recovered.Match.ID != match.ID || recovered.ViewerID != host.id || recovered.Match.Timer == nil {
			t.Fatal("reattach did not restore the reserved match participant")
		}
		if err := h.owner.Apply(t.Context(), host.who, old, h.command(host, "game.act", action(recovered.Match, 1))); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("expired transport acted: %v", err)
		}
		h.drain()
		host.peer.Stop(CloseRetry, "transport interrupted again")
		awaitSnapshot(t, watch.peer, func(s *Snapshot) bool { return !s.Match.Players[0].Connected })
		time.Sleep(5 * time.Second)
		final := awaitSnapshot(t, watch.peer, func(s *Snapshot) bool { return s.Phase == "results" }).Room
		if final.HostID != watch.id || final.Match.Result.Reason != game.Forfeit ||
			len(final.Match.Result.Winners) != 1 || final.Match.Result.Winners[0] != opponent.id {
			t.Fatal("reservation expiry failed to award the game or transfer authority")
		}
		if _, err := h.owner.Membership(t.Context(), host.who); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("expired membership restored: %v", err)
		}
		h.apply(watch, "room.return_to_lobby", map[string]string{"matchId": final.Match.ID}, nil)
	})
}

func TestGameSpecificSpectatingAndOwnerCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var cleanups atomic.Int32
		games := game.MustRegistry(game.Register(gametest.Rules{Cleaned: &cleanups}))
		h, host := setupMatchRoom(t, games, gametest.Relay, "spectate")
		defer h.registry.Close()
		a, b := h.join("A", Player), h.join("B", Player)
		h.ready(a)
		h.ready(b)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		before := h.view(a).Room
		if !before.CanSpectate || !strings.Contains(string(before.Match.Projection), "private-card") {
			t.Fatal("player did not see the game-enabled choice to spectate")
		}
		h.apply(a, "room.set_role", map[string]string{"role": Spectator}, nil)
		after := h.view(a).Room
		if !after.Match.Players[0].Forfeited || after.Match.NextActionSequence != 0 ||
			strings.Contains(string(after.Match.Projection), "private-card") {
			t.Fatal("relinquishing the seat retained its privileges or private view")
		}
		h.apply(a, "game.act", action(after.Match, 1), ErrForbidden)
		h.apply(a, "room.set_role", map[string]string{"role": Player}, ErrPhase)
		h.registry.Close()
		if cleanups.Load() != 1 {
			t.Fatal("closing an active owner did not clean up its game exactly once")
		}
	})
}

func TestGameActionSequenceSurvivesReceiptEviction(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, host := setupMatchRoom(t, gametest.Registry(), gametest.Relay, "spectate")
		defer h.registry.Close()
		a, b := h.join("A", Player), h.join("B", Player)
		h.ready(a)
		h.ready(b)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		h.apply(a, "game.act", action(h.view(a).Room.Match, 1), nil)
		round := h.view(a).Room.Match
		original := h.command(a, "game.act", action(round, 2))
		if err := h.owner.Apply(t.Context(), a.who, a.peer, original); err != nil {
			t.Fatal(err)
		}
		h.drain()
		for range receiptCapacity {
			h.apply(a, "room.set_role", map[string]string{"role": Player}, nil)
		}
		before := h.view(a).Room.Match
		if before.WindowID != round.WindowID || before.NextActionSequence != 3 {
			t.Fatal("the same action window should still be awaiting a second player")
		}
		if err := h.owner.Apply(t.Context(), a.who, a.peer, original); !errors.Is(err, ErrStaleAction) {
			t.Fatalf("action replay after receipt eviction: %v", err)
		}
		if after := h.view(a).Room.Match; after.Sequence != before.Sequence {
			t.Fatal("a stale replay advanced the match")
		}
	})
}

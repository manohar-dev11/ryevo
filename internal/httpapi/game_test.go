package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coder/websocket"
	"ryevo/internal/gametest"
	"ryevo/internal/lobby"
)

func TestDefaultCatalogOnlyContainsLobbyPreviews(t *testing.T) {
	f := newRoomFixture(t, nil)
	data, _ := f.request(http.MethodGet, "/api/v1/games", nil, nil, 200)
	var catalog []lobby.Game
	if err := json.Unmarshal(data, &catalog); err != nil || len(catalog) != 3 {
		t.Fatal("invalid preview catalog")
	}
	for _, item := range catalog {
		if item.Playable || item.Key == gametest.Relay || item.Key == gametest.Duel {
			t.Fatal("test rules are visible in the regular catalog")
		}
	}
}

func gameWireView(t *testing.T, conn *websocket.Conn, condition func(lobby.Frame) bool) (lobby.Frame, []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("read match projection: %v", err)
		}
		var frame lobby.Frame
		if err := json.Unmarshal(data, &frame); err != nil {
			t.Fatal("invalid match frame")
		}
		if frame.Room != nil && condition(frame) {
			return frame, data
		}
	}
}

func TestGameWireProjectionsAndRefresh(t *testing.T) {
	f := newRoomFixture(t, gametest.Registry())
	host, one, two := f.guest("Host"), f.guest("One"), f.guest("Two")
	data, _ := f.request("POST", "/api/v1/rooms", lobby.CreateOptions{GameKey: gametest.Relay, HostMode: "spectate"}, host, 201)
	var room lobby.Admission
	if err := json.Unmarshal(data, &room); err != nil || room.Invite == nil {
		t.Fatal("create did not produce an invitation")
	}
	for _, cookie := range []*http.Cookie{one, two} {
		f.request("POST", "/api/v1/rooms/join", lobby.JoinOptions{RoomCode: room.Invite.Code, Role: lobby.Player}, cookie, 200)
	}
	hostSocket := f.socket(room.RoomID, host, browserOrigin, 101)
	first := f.socket(room.RoomID, one, browserOrigin, 101)
	second := f.socket(room.RoomID, two, browserOrigin, 101)
	// The upgrade can finish before the room owner attaches its new peer.
	// Wait for those roster revisions before sending versioned lobby commands.
	gameWireView(t, hostSocket, func(f lobby.Frame) bool {
		return len(f.Room.Members) == 3 && !slices.ContainsFunc(f.Room.Members, func(m lobby.MemberView) bool {
			return m.Presence != "connected"
		})
	})

	send := func(conn *websocket.Conn, id, kind, body string) {
		t.Helper()
		writeFrame(t, conn, lobby.Command{Version: 1, Type: "sync.request", RequestID: "sync-" + id})
		snapshot, _ := gameWireView(t, conn, func(f lobby.Frame) bool { return f.RequestID == "sync-"+id })
		writeFrame(t, conn, lobby.Command{
			Version: 1, Type: kind, RequestID: id, Stream: snapshot.Stream, Revision: snapshot.Revision, Payload: json.RawMessage(body),
		})
	}
	send(first, "ready-one", "room.set_ready", `{"ready":true}`)
	readFrame(t, first, "command.accepted")
	send(second, "ready-two", "room.set_ready", `{"ready":true}`)
	readFrame(t, second, "command.accepted")
	send(hostSocket, "start", "room.start_match", `{}`)
	readFrame(t, hostSocket, "command.accepted")

	active := func(f lobby.Frame) bool { return f.Room.Phase == "active" }
	spectator, hostWire := gameWireView(t, hostSocket, active)
	a, firstWire := gameWireView(t, first, active)
	b, secondWire := gameWireView(t, second, active)
	secretA := []byte("private-card-" + a.Room.ViewerID)
	secretB := []byte("private-card-" + b.Room.ViewerID)
	if spectator.Room.HostID != spectator.Room.ViewerID || bytes.Contains(hostWire, []byte("privateCard")) ||
		bytes.Contains(hostWire, []byte("correctAnswer")) || bytes.Contains(hostWire, []byte("roomCode")) ||
		!bytes.Contains(firstWire, secretA) || bytes.Contains(firstWire, secretB) ||
		!bytes.Contains(secondWire, secretB) || bytes.Contains(secondWire, secretA) {
		t.Fatal("match delivery did not honor recipient visibility")
	}
	intent := func(f lobby.Frame, sequence uint64) string {
		body, err := json.Marshal(map[string]any{
			"matchId": f.Room.Match.ID, "windowId": f.Room.Match.WindowID, "actionSequence": sequence,
			"action": map[string]int{"choice": 3},
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	send(hostSocket, "spectator-action", "game.act", intent(spectator, 1))
	if frame := readFrame(t, hostSocket, "error"); frame.Error.Code != "FORBIDDEN" {
		t.Fatal("spectating host submitted a gameplay action")
	}
	send(first, "turn", "game.act", intent(a, 1))
	// The acknowledged turn opens the simultaneous action window.
	turnReceipt := readFrame(t, first, "command.accepted")
	writeFrame(t, first, lobby.Command{Version: 1, Type: "sync.request", RequestID: "round"})
	round, _ := gameWireView(t, first, func(f lobby.Frame) bool {
		return f.RequestID == "round" && f.Revision >= turnReceipt.Revision
	})
	send(first, "answer", "game.act", intent(round, 2))
	readFrame(t, first, "command.accepted")

	restored := f.socket(room.RoomID, one, browserOrigin, 101)
	fresh, freshWire := gameWireView(t, restored, active)
	if fresh.Room.ViewerID != a.Room.ViewerID || fresh.Room.Match.ID != a.Room.Match.ID ||
		!bytes.Contains(freshWire, secretA) || !bytes.Contains(freshWire, []byte(`"choice":3`)) ||
		bytes.Contains(freshWire, secretB) || bytes.Contains(freshWire, []byte("correctAnswer")) {
		t.Fatal("refresh did not recover the correct private view")
	}
	writeFrame(t, second, lobby.Command{Version: 1, Type: "sync.request", RequestID: "other-answer"})
	_, otherWire := gameWireView(t, second, func(f lobby.Frame) bool { return f.RequestID == "other-answer" })
	if bytes.Contains(otherWire, []byte(`"choice"`)) || bytes.Contains(otherWire, secretA) ||
		bytes.Contains(otherWire, []byte("correctAnswer")) {
		t.Fatal("another player's locked answer or card leaked")
	}
}

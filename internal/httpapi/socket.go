package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"
	"ryevo/internal/lobby"
)

func (m *Multiplayer) socket(w http.ResponseWriter, r *http.Request) {
	var protocols []string
	for _, line := range r.Header.Values("Sec-WebSocket-Protocol") {
		for _, item := range strings.Split(line, ",") {
			protocols = append(protocols, strings.TrimSpace(item))
		}
	}
	if r.Method != http.MethodGet || !slices.Contains(protocols, lobby.Subprotocol) {
		writeError(w, r, http.StatusBadRequest, "UNSUPPORTED_VERSION", "Use the Ryevo v1 WebSocket subprotocol.")
		return
	}
	if !m.allow(w, r, quota{"socket/ip/" + address(r), 180}, quota{"socket/guest/" + session(r).ID, 36}) {
		return
	}
	who := session(r)
	owner := m.rooms.Lookup(r.PathValue("roomId"))
	if _, err := owner.Membership(r.Context(), who); err != nil {
		multiplayerError(w, r, err)
		return
	}
	select {
	case m.sockets <- struct{}{}:
		defer func() { <-m.sockets }()
	default:
		multiplayerError(w, r, lobby.ErrBusy)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		Subprotocols: []string{lobby.Subprotocol}, OriginPatterns: m.origins,
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(lobby.MaxMessageBytes)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	peer := lobby.NewPeer()
	attachCtx, finish := context.WithTimeout(ctx, 3*time.Second)
	err = owner.Attach(attachCtx, who, peer)
	finish()
	if err != nil {
		if errors.Is(err, lobby.ErrUnavailable) {
			_ = conn.Close(lobby.CloseRoom, "Room unavailable")
		} else {
			_ = conn.Close(lobby.CloseRetry, "Please reconnect")
		}
		return
	}
	readDone := make(chan struct{})
	messageLimit := 20
	if m.publicOrigin != "" {
		messageLimit = 12
	}
	go func() {
		defer close(readDone)
		defer peer.Stop(lobby.CloseRetry, "Connection ended")
		var window time.Time
		count := 0
		for {
			typeOfMessage, body, err := conn.Read(ctx)
			if err != nil {
				return
			}
			select {
			case <-peer.Done():
				return
			default:
			}
			now := time.Now()
			if !now.Before(window) {
				window = now.Add(time.Second)
				count = 0
			}
			count++
			if count > messageLimit {
				peer.Stop(int(websocket.StatusPolicyViolation), "Room message rate exceeded")
				return
			}
			if typeOfMessage != websocket.MessageText {
				peer.Reject("", lobby.ErrInvalid)
				continue
			}
			cmd, err := lobby.ParseCommand(body)
			if err == nil {
				commandCtx, done := context.WithTimeout(ctx, 3*time.Second)
				err = owner.Apply(commandCtx, who, peer, cmd)
				done()
			}
			if err != nil {
				peer.Reject(cmd.RequestID, err)
			}
		}
	}()
	defer func() { cancel(); _ = conn.CloseNow(); <-readDone }()
	writeSocket(ctx, conn, peer)
}

func writeSocket(ctx context.Context, conn *websocket.Conn, peer *lobby.Peer) {
	defer peer.Stop(lobby.CloseRetry, "Connection ended")
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		// A revoked or replaced connection may have queued snapshots. Drop those before closing.
		select {
		case <-peer.Done():
			end := peer.Termination()
			_ = conn.Close(websocket.StatusCode(end.Code), end.Reason)
			return
		default:
		}
		select {
		case <-peer.Done():
			continue
		case frame := <-peer.Messages():
			select {
			case <-peer.Done():
				continue
			default:
			}
			data, err := json.Marshal(frame)
			if err != nil || len(data) > 64<<10 {
				return
			}
			writeCtx, done := context.WithTimeout(ctx, 3*time.Second)
			err = conn.Write(writeCtx, websocket.MessageText, data)
			done()
			if err != nil {
				return
			}
		case <-heartbeat.C:
			pingCtx, done := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(pingCtx)
			done()
			if err != nil {
				return
			}
		}
	}
}

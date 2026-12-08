//go:build ryevo_load

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"ryevo/internal/game"
	"ryevo/internal/games/boards"
	"ryevo/internal/guest"
	"ryevo/internal/lobby"
)

// TestLocalRoomLoad owns its listener and in-memory store. It has no target,
// credential, or database URL inputs. Run it separately from browser suites.
func TestLocalRoomLoad(t *testing.T) {
	counts := valueOrLoadCounts(os.Getenv("RYEVO_LOAD_CONNECTIONS"))
	for _, input := range strings.Split(counts, ",") {
		count, err := strconv.Atoi(input)
		if err != nil || !slices.Contains([]int{10, 25, 50, 100, 250, 500}, count) {
			t.Fatal("use one or more supported local connection counts")
		}
		t.Run(input, func(t *testing.T) { runLocalRoomLoad(t, count) })
	}
}

func valueOrLoadCounts(value string) string {
	if value == "" {
		return "10,25,50,100"
	}
	return value
}

type percentileSummary struct {
	N    int     `json:"n"`
	Mean float64 `json:"mean_ms"`
	P95  float64 `json:"p95_ms"`
	P99  float64 `json:"p99_ms"`
}

func summarize(samples []time.Duration) percentileSummary {
	slices.Sort(samples)
	var sum time.Duration
	for _, value := range samples {
		sum += value
	}
	n := len(samples)
	return percentileSummary{n, float64(sum) / float64(n) / 1e6,
		float64(samples[(95*n+99)/100-1]) / 1e6,
		float64(samples[(99*n+99)/100-1]) / 1e6}
}

type loadGuest struct {
	address string
	cookie  *http.Cookie
}

type loadApp struct {
	*httptest.Server
	frames atomic.Int64
}

func (app *loadApp) request(ctx context.Context, who *loadGuest, method, path string, body, dest any, code int) error {
	buf, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, app.URL+path, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Origin", app.URL)
	req.Header.Set("X-Load-Fixture-Peer", who.address)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "load-room")
	if who.cookie != nil {
		req.AddCookie(who.cookie)
	}
	res, err := app.Client().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != code {
		return fmt.Errorf("%s %s returned %d instead of %d", method, path, res.StatusCode, code)
	}
	if cookies := res.Cookies(); len(cookies) == 1 {
		who.cookie = cookies[0]
	}
	if dest != nil {
		return json.NewDecoder(res.Body).Decode(dest)
	}
	_, err = io.Copy(io.Discard, res.Body)
	return err
}

type loadSocket struct {
	conn    *websocket.Conn
	latest  atomic.Pointer[lobby.Frame]
	updated chan struct{}
	replies chan lobby.Frame
	done    chan struct{}
	serial  int
}

func (app *loadApp) dial(ctx context.Context, who *loadGuest, room string) (*loadSocket, error) {
	head := http.Header{"Origin": {app.URL}, "Cookie": {who.cookie.Name + "=" + who.cookie.Value}, "X-Load-Fixture-Peer": {who.address}}
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(app.URL, "http")+"/ws/v1/rooms/"+room,
		&websocket.DialOptions{HTTPHeader: head, Subprotocols: []string{lobby.Subprotocol}})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(64 << 10)
	client := &loadSocket{conn: conn, updated: make(chan struct{}, 1), replies: make(chan lobby.Frame, 1), done: make(chan struct{})}
	go func() {
		defer close(client.done)
		for {
			frame := new(lobby.Frame)
			if err := wsjson.Read(ctx, conn, frame); err != nil {
				return
			}
			app.frames.Add(1)
			if frame.Room != nil {
				client.latest.Store(frame)
				select {
				case client.updated <- struct{}{}:
				default:
				}
			} else {
				select {
				case client.replies <- *frame:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return client, nil
}

func (client *loadSocket) wait(ctx context.Context, revision uint64, phase string) (*lobby.Frame, error) {
	for {
		frame := client.latest.Load()
		if frame != nil && frame.Revision >= revision && (phase == "" || frame.Room.Phase == phase) {
			return frame, nil
		}
		select {
		case <-client.updated:
		case <-client.done:
			return nil, fmt.Errorf("socket closed before snapshot")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (client *loadSocket) send(ctx context.Context, snap *lobby.Frame, command string, body any) (uint64, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	client.serial++
	request := strconv.Itoa(client.serial)
	cmd := lobby.Command{Version: 1, Type: command, RequestID: request, Stream: snap.Stream, Revision: snap.Revision, Payload: raw}
	if err := wsjson.Write(ctx, client.conn, cmd); err != nil {
		return 0, err
	}
	select {
	case reply := <-client.replies:
		if reply.RequestID != request || reply.Type != "command.accepted" {
			return 0, fmt.Errorf("%s was rejected: %v", command, reply.Error)
		}
		return reply.Revision, nil
	case <-client.done:
		return 0, fmt.Errorf("socket closed before acknowledgement")
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

type loadRoom struct {
	id      string
	clients []*loadSocket
	guests  []loadGuest
}

func playLoadRoom(ctx context.Context, app *loadApp, room loadRoom) ([]time.Duration, time.Duration, error) {
	host, player, spectator := room.clients[0], room.clients[1], room.clients[2]
	var revision uint64
	send := func(client *loadSocket, command string, payload any) error {
		frame, err := client.wait(ctx, revision, "")
		if err == nil {
			revision, err = client.send(ctx, frame, command, payload)
		}
		return err
	}
	for _, seat := range room.clients[:2] {
		if err := send(seat, "room.set_ready", map[string]bool{"ready": true}); err != nil {
			return nil, 0, err
		}
	}
	if err := send(host, "room.start_match", struct{}{}); err != nil {
		return nil, 0, err
	}
	var actions []time.Duration
	for _, cell := range []int{0, 3, 1, 4, 2} {
		frame, err := spectator.wait(ctx, revision, "active")
		if err != nil {
			return nil, 0, err
		}
		var board struct {
			TurnMemberID string `json:"turnMemberId"`
		}
		if err = json.Unmarshal(frame.Room.Match.Projection, &board); err != nil {
			return nil, 0, err
		}
		actor := host
		if player.latest.Load().Room.ViewerID == board.TurnMemberID {
			actor = player
		}
		actionFrame, err := actor.wait(ctx, frame.Revision, "active")
		if err != nil {
			return nil, 0, err
		}
		match := actionFrame.Room.Match
		start := time.Now()
		revision, err = actor.send(ctx, actionFrame, "game.act", map[string]any{
			"matchId": match.ID, "windowId": match.WindowID, "actionSequence": match.NextActionSequence,
			"action": map[string]int{"cell": cell},
		})
		if err != nil {
			return nil, 0, err
		}
		if _, err = spectator.wait(ctx, revision, ""); err != nil {
			return nil, 0, err
		}
		actions = append(actions, time.Since(start))
	}
	finished, err := spectator.wait(ctx, revision, "results")
	if err != nil {
		return nil, 0, err
	}
	revision = finished.Revision
	if err := send(host, "room.return_to_lobby", map[string]string{"matchId": finished.Room.Match.ID}); err != nil {
		return nil, 0, err
	}
	if err := send(host, "room.select_game", map[string]string{"gameKey": "connect-four"}); err != nil {
		return nil, 0, err
	}
	prior := spectator.latest.Load().Room.ViewerID
	_ = spectator.conn.CloseNow()
	start := time.Now()
	replacement, err := app.dial(ctx, &room.guests[2], room.id)
	if err != nil {
		return nil, 0, err
	}
	defer replacement.conn.CloseNow()
	final, err := replacement.wait(ctx, revision, "lobby")
	if err != nil {
		return nil, 0, err
	}
	if final.Room.ViewerID != prior || final.Room.Settings.GameKey != "connect-four" {
		return nil, 0, fmt.Errorf("reconnect lost the admitted member or selected game")
	}
	return actions, time.Since(start), nil
}

func memorySample() (uint64, int) {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc, runtime.NumGoroutine()
}

func runtimeCPU() float64 {
	samples := []metrics.Sample{{Name: "/cpu/classes/user:cpu-seconds"}}
	metrics.Read(samples)
	return samples[0].Value.Float64()
}

func runLocalRoomLoad(t *testing.T, connections int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	store, err := guest.Open(ctx, ":memory:", "", make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	games := game.MustRegistry(game.Register(boards.TicTacToe()), game.Register(boards.FourInARow()))
	rooms := lobby.NewRegistry(lobby.Options{Grace: 10 * time.Second, Idle: 2 * time.Second, Countdown: 20 * time.Millisecond, Games: games})
	defer rooms.Close()
	server := httptest.NewUnstartedServer(nil)
	multiplayer := NewMultiplayer(store, rooms, MultiplayerOptions{Origins: []string{"http://" + server.Listener.Addr().String()}})
	handler := New(Options{Logger: quietLogger(), Multiplayer: multiplayer})
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Synthetic peers share the fixture's one loopback socket address.
		r.RemoteAddr = r.Header.Get("X-Load-Fixture-Peer") + ":50000"
		handler.ServeHTTP(w, r)
	})
	server.Start()
	defer server.Close()
	app := &loadApp{Server: server}
	baseHeap, baseGoroutines := memorySample()
	var enrolls, creates, joins, upgrades []time.Duration
	guests := make([]loadGuest, connections)
	startWindow := time.Now()
	for i := range guests {
		if i != 0 && i%200 == 0 {
			// Keep the application limiter in place for the largest runs.
			time.Sleep(time.Until(startWindow.Add(time.Minute + time.Second)))
			startWindow = time.Now()
		}
		guests[i].address = fmt.Sprintf("198.18.%d.%d", i/254, i%254+1)
		start := time.Now()
		if err := app.request(ctx, &guests[i], "POST", "/api/v1/guest/sessions", map[string]string{"displayName": fmt.Sprintf("Test guest %d", i)}, nil, 201); err != nil {
			t.Fatal(err)
		}
		enrolls = append(enrolls, time.Since(start))
	}
	var groups []loadRoom
	var all []*loadSocket
	defer func() {
		for _, peer := range all {
			_ = peer.conn.CloseNow()
		}
	}()
	startWindow = time.Now()
	for group := range connections / 5 {
		if group == 80 {
			time.Sleep(time.Until(startWindow.Add(time.Minute + time.Second)))
		}
		roster := guests[group*5 : group*5+5]
		var admission lobby.Admission
		start := time.Now()
		if err := app.request(ctx, &roster[0], "POST", "/api/v1/rooms", lobby.CreateOptions{GameKey: "tic-tac-toe", HostMode: "play"}, &admission, 201); err != nil {
			t.Fatal(err)
		}
		creates = append(creates, time.Since(start))
		room := loadRoom{id: admission.RoomID, guests: roster}
		for i := range roster {
			if i > 0 {
				role := lobby.Spectator
				if i == 1 {
					role = lobby.Player
				}
				start := time.Now()
				if err := app.request(ctx, &roster[i], "POST", "/api/v1/rooms/join", lobby.JoinOptions{RoomCode: admission.Invite.Code, Role: role}, nil, 200); err != nil {
					t.Fatal(err)
				}
				joins = append(joins, time.Since(start))
			}
			start := time.Now()
			socket, err := app.dial(ctx, &roster[i], room.id)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, socket)
			room.clients = append(room.clients, socket)
			if _, err := socket.wait(ctx, 0, "lobby"); err != nil {
				t.Fatal(err)
			}
			upgrades = append(upgrades, time.Since(start))
		}
		groups = append(groups, room)
	}
	liveHeap, liveGoroutines := memorySample()
	if len(multiplayer.sockets) != connections {
		t.Fatal("fixture did not reach the requested concurrent sockets")
	}
	framesBefore := app.frames.Load()
	cpuBefore := runtimeCPU()
	workStarted := time.Now()
	type outcome struct {
		actions   []time.Duration
		reconnect time.Duration
		err       error
	}
	results := make(chan outcome, len(groups))
	var workers sync.WaitGroup
	for _, room := range groups {
		workers.Go(func() {
			work, finish := context.WithTimeout(ctx, 15*time.Second)
			defer finish()
			actions, reconnect, err := playLoadRoom(work, app, room)
			results <- outcome{actions, reconnect, err}
		})
	}
	workers.Wait()
	close(results)
	workTime := time.Since(workStarted)
	cpuTime := runtimeCPU() - cpuBefore
	frameCount := app.frames.Load() - framesBefore
	var actionTimes, reconnectTimes []time.Duration
	for result := range results {
		if result.err != nil {
			t.Error(result.err)
			continue
		}
		actionTimes = append(actionTimes, result.actions...)
		reconnectTimes = append(reconnectTimes, result.reconnect)
	}
	if t.Failed() {
		return
	}
	cleanupStarted := time.Now()
	for _, peer := range all {
		_ = peer.conn.CloseNow()
	}
	for time.Since(cleanupStarted) < 6*time.Second {
		empty := len(multiplayer.sockets) == 0
		for _, room := range groups {
			empty = empty && rooms.Lookup(room.id) == nil
		}
		if empty {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if len(multiplayer.sockets) != 0 {
		t.Fatal("socket handlers remained after cleanup")
	}
	for _, room := range groups {
		if rooms.Lookup(room.id) != nil {
			t.Fatal("inactive room remained after cleanup")
		}
	}
	cleanHeap, cleanGoroutines := memorySample()
	encoded, err := json.Marshal(map[string]any{
		"connections": connections, "rooms": len(groups), "enroll": summarize(enrolls), "create": summarize(creates), "join": summarize(joins),
		"upgrade": summarize(upgrades), "action": summarize(actionTimes), "reconnect": summarize(reconnectTimes),
		"frames": frameCount, "cpu_seconds": cpuTime, "work_ms": float64(workTime) / 1e6,
		"heap_bytes": []uint64{baseHeap, liveHeap, cleanHeap}, "goroutines": []int{baseGoroutines, liveGoroutines, cleanGoroutines},
		"cleanup_ms": float64(time.Since(cleanupStarted)) / 1e6,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(encoded))
}

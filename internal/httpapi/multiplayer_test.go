package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"ryevo/internal/game"
	"ryevo/internal/guest"
	"ryevo/internal/lobby"
)

const browserOrigin = "http://127.0.0.1:15173"
const publicTestOrigin = "https://alpha.example.test"

type roomFixture struct {
	t    *testing.T
	http *httptest.Server
}

func roomApp(t *testing.T, options MultiplayerOptions, games *game.Registry) *App {
	t.Helper()
	store, err := guest.Open(context.Background(), ":memory:", "", make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	roster := lobby.NewRegistry(lobby.Options{Grace: time.Minute, Idle: time.Hour, Countdown: 10 * time.Millisecond, Games: games})
	t.Cleanup(roster.Close)
	return New(Options{Logger: quietLogger(), Multiplayer: NewMultiplayer(store, roster, options)})
}

func newRoomFixture(t *testing.T, games *game.Registry) roomFixture {
	t.Helper()
	server := httptest.NewServer(roomApp(t, MultiplayerOptions{Origins: []string{browserOrigin}}, games))
	t.Cleanup(server.Close)
	return roomFixture{t, server}
}

func (f roomFixture) request(method, path string, body any, cookie *http.Cookie, status int) ([]byte, *http.Cookie) {
	f.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		f.t.Fatal(err)
	}
	req, err := http.NewRequest(method, f.http.URL+path, bytes.NewReader(data))
	if err != nil {
		f.t.Fatal(err)
	}
	req.Header.Set("Origin", browserOrigin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "create-fixture")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res, err := f.http.Client().Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer res.Body.Close()
	data, err = io.ReadAll(res.Body)
	if err != nil || res.StatusCode != status {
		f.t.Fatalf("%s %s = %d %s: %v", method, path, res.StatusCode, data, err)
	}
	for _, c := range res.Cookies() {
		return data, c
	}
	return data, nil
}

func (f roomFixture) guest(name string) *http.Cookie {
	f.t.Helper()
	_, cookie := f.request("POST", "/api/v1/guest/sessions", map[string]string{"displayName": name}, nil, 201)
	if cookie == nil || !cookie.HttpOnly || cookie.Secure || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode {
		f.t.Fatal("incorrect local guest cookie policy")
	}
	return cookie
}

func (f roomFixture) socket(roomID string, cookie *http.Cookie, origin string, status int) *websocket.Conn {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	headers := http.Header{"Origin": []string{origin}}
	if cookie != nil {
		headers.Set("Cookie", cookie.Name+"="+cookie.Value)
	}
	conn, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(f.http.URL, "http")+"/ws/v1/rooms/"+roomID,
		&websocket.DialOptions{HTTPHeader: headers, Subprotocols: []string{lobby.Subprotocol}})
	if res == nil || res.StatusCode != status {
		f.t.Fatalf("WebSocket upgrade expected %d: %v", status, err)
	}
	if status == 101 {
		if err != nil || conn.Subprotocol() != lobby.Subprotocol {
			f.t.Fatalf("socket dial: %v", err)
		}
		f.t.Cleanup(func() { _ = conn.CloseNow() })
	}
	return conn
}

func readFrame(t *testing.T, conn *websocket.Conn, kind string) lobby.Frame {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("waiting for %s: %v", kind, err)
		}
		var frame lobby.Frame
		if err = json.Unmarshal(data, &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Type == kind {
			return frame
		}
		if kind == "command.accepted" && frame.Type == "error" {
			t.Fatalf("command %q was rejected: %v", frame.RequestID, frame.Error)
		}
	}
}

func writeFrame(t *testing.T, conn *websocket.Conn, frame any) {
	t.Helper()
	data, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = conn.Write(ctx, websocket.MessageText, data); err != nil {
		t.Fatal(err)
	}
}

func TestGuestOriginAndProductionCookie(t *testing.T) {
	app := roomApp(t, MultiplayerOptions{Origins: []string{publicTestOrigin}, PublicOrigin: publicTestOrigin}, nil)
	for _, origin := range []string{"", "http://alpha.example.test", "https://alpha.example.test.evil.test", publicTestOrigin} {
		req := httptest.NewRequest("POST", "/api/v1/guest/sessions", strings.NewReader(`{"displayName":"Host"}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		app.ServeHTTP(res, req)
		if origin != publicTestOrigin {
			if res.Code != http.StatusForbidden || len(res.Result().Cookies()) > 0 {
				t.Fatal("cross-origin session accepted")
			}
			continue
		}
		cookies := res.Result().Cookies()
		if res.Code != http.StatusCreated || len(cookies) != 1 || cookies[0].Name != "__Host-ryevo_session" || !cookies[0].Secure ||
			!cookies[0].HttpOnly || cookies[0].Path != "/" || cookies[0].Domain != "" || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Fatal("invalid production cookie")
		}
		get := httptest.NewRequest("GET", "/api/v1/guest/session", nil)
		get.AddCookie(cookies[0])
		recovered := httptest.NewRecorder()
		app.ServeHTTP(recovered, get)
		if recovered.Code != 200 || recovered.Body.String() != res.Body.String() {
			t.Fatal("guest identity changed on reload")
		}
	}
}

func TestPrivateAlphaEnrollmentAndInvitations(t *testing.T) {
	const code = "local-fixture-code"
	app := roomApp(t, MultiplayerOptions{
		Origins: []string{publicTestOrigin}, PublicOrigin: publicTestOrigin, AlphaAccessCode: code,
	}, nil)
	request := func(method, path, body string, cookie *http.Cookie, attempt int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://internal.example.test"+path, strings.NewReader(body))
		r.Header.Set("Origin", publicTestOrigin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", "alpha-room-retry")
		r.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", attempt))
		r.Header.Set("X-Forwarded-Host", "untrusted.example.test")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	info := request("GET", "/api/v1/info", "", nil, 0)
	if info.Code != 200 || !strings.Contains(info.Body.String(), `"alphaAccessRequired":true`) || strings.Contains(info.Body.String(), code) ||
		info.Header().Get("Strict-Transport-Security") != "max-age=31536000" ||
		!strings.Contains(info.Header().Get("Content-Security-Policy"), "connect-src 'self' wss://alpha.example.test") {
		t.Fatal("public metadata or HTTPS headers for the alpha are incorrect")
	}
	for i := range 12 {
		result := request("POST", "/api/v1/guest/sessions", `{"displayName":"Visitor","alphaCode":"wrong"}`, nil, i)
		if result.Code != 403 || !strings.Contains(result.Body.String(), "ALPHA_ACCESS_REQUIRED") || len(result.Result().Cookies()) != 0 {
			t.Fatal("incorrect code did not block enrollment")
		}
	}
	flood := request("POST", "/api/v1/guest/sessions", `{"displayName":"Visitor"}`, nil, 12)
	if flood.Code != 429 || flood.Header().Get("Retry-After") != "60" {
		t.Fatal("changing the forwarded peer bypassed the failed-enrollment limit")
	}
	guest := request("POST", "/api/v1/guest/sessions", `{"displayName":"Host","alphaCode":"`+code+`"}`, nil, 0)
	cookies := guest.Result().Cookies()
	if guest.Code != 201 || len(cookies) != 1 {
		t.Fatal("valid enrollment did not create a guest")
	}
	cookie := cookies[0]
	recovered := request("POST", "/api/v1/guest/sessions", `{"displayName":"Host"}`, cookie, 0)
	if recovered.Code != 200 || recovered.Body.String() != guest.Body.String() {
		t.Fatal("an enrolled guest could not recover without the code")
	}
	create := request("POST", "/api/v1/rooms", `{"gameKey":"tic-tac-toe","hostMode":"play"}`, cookie, 0)
	var room lobby.Admission
	if create.Code != 201 || json.Unmarshal(create.Body.Bytes(), &room) != nil || room.Invite == nil ||
		!strings.HasPrefix(room.Invite.URL, publicTestOrigin+"/join#invite=") {
		t.Fatal("created invitation did not use the canonical HTTPS origin")
	}
	retry := request("POST", "/api/v1/rooms", `{"gameKey":"tic-tac-toe","hostMode":"play"}`, cookie, 0)
	if retry.Code != 200 || retry.Body.String() != create.Body.String() {
		t.Fatal("idempotent creation changed the invitation")
	}
	get := request("GET", "/api/v1/rooms/"+room.RoomID+"/invitation", "", cookie, 0)
	var fetched lobby.Invite
	if get.Code != 200 || json.Unmarshal(get.Body.Bytes(), &fetched) != nil || fetched != *room.Invite {
		t.Fatal("subsequent invitation did not match the original")
	}
	join := request("POST", "/api/v1/rooms/join", `{"roomCode":"`+room.Invite.Code+`","role":"spectator"}`, nil, 0)
	if join.Code != 401 {
		t.Fatal("an invitation bypassed guest enrollment")
	}
}

func TestProductionSessionLookupsAreRateLimited(t *testing.T) {
	app := roomApp(t, MultiplayerOptions{Origins: []string{publicTestOrigin}, PublicOrigin: publicTestOrigin}, nil)
	for i := range 361 {
		req := httptest.NewRequest("GET", "/api/v1/guest/session", nil)
		req.AddCookie(&http.Cookie{Name: "__Host-ryevo_session", Value: strings.Repeat("A", 43)})
		res := httptest.NewRecorder()
		app.ServeHTTP(res, req)
		if i < 360 && res.Code != 401 || i == 360 && res.Code != 429 {
			t.Fatalf("guest lookup %d returned %d", i+1, res.Code)
		}
	}
}

func TestSocketAuthorizationRevisionAndDuplication(t *testing.T) {
	f := newRoomFixture(t, nil)
	host := f.guest("Host")
	player := f.guest("Player")
	data, _ := f.request("POST", "/api/v1/rooms", lobby.CreateOptions{GameKey: "tic-tac-toe", HostMode: "spectate"}, host, 201)
	var room lobby.Admission
	if err := json.Unmarshal(data, &room); err != nil || room.Invite == nil {
		t.Fatal("room creation did not return an invitation")
	}
	f.socket(room.RoomID, nil, browserOrigin, 401)
	f.socket(room.RoomID, host, "http://evil.test", 403)
	f.socket(room.RoomID, player, browserOrigin, 404)
	f.request("POST", "/api/v1/rooms/join", lobby.JoinOptions{RoomCode: room.Invite.Code, Role: lobby.Player}, player, 200)
	f.request("GET", "/api/v1/rooms/"+room.RoomID+"/invitation", nil, player, 403)
	hostSocket := f.socket(room.RoomID, host, browserOrigin, 101)
	hostSnapshot := readFrame(t, hostSocket, "room.snapshot")
	if hostSnapshot.Room.HostID != room.MemberID || hostSnapshot.Room.Members[0].Role != lobby.Spectator {
		t.Fatal("host role and authority diverged")
	}
	playerSocket := f.socket(room.RoomID, player, browserOrigin, 101)
	initial := readFrame(t, playerSocket, "room.snapshot")
	intent := lobby.Command{Version: 1, Type: "room.close", RequestID: "attempt-close", Stream: initial.Stream, Revision: initial.Revision, Payload: json.RawMessage(`{}`)}
	writeFrame(t, playerSocket, intent)
	if frame := readFrame(t, playerSocket, "error"); frame.Error.Code != "FORBIDDEN" {
		t.Fatal("player received host privileges")
	}
	intent.Type, intent.RequestID, intent.Payload = "room.set_ready", "ready-1", json.RawMessage(`{"ready":true,"hostId":"spoof"}`)
	writeFrame(t, playerSocket, intent)
	if frame := readFrame(t, playerSocket, "error"); frame.Error.Code != "INVALID_INPUT" {
		t.Fatal("unknown command fields accepted")
	}
	intent.Payload = json.RawMessage(`{"ready":true}`)
	writeFrame(t, playerSocket, intent)
	accepted := readFrame(t, playerSocket, "command.accepted")
	if accepted.Duplicate || accepted.Revision <= initial.Revision {
		t.Fatal("command was not processed")
	}
	writeFrame(t, playerSocket, intent)
	duplicate := readFrame(t, playerSocket, "command.accepted")
	if !duplicate.Duplicate || duplicate.Revision != accepted.Revision {
		t.Fatal("duplicate mutation was applied twice")
	}
	intent.Payload = json.RawMessage(`{"ready":false}`)
	writeFrame(t, playerSocket, intent)
	if frame := readFrame(t, playerSocket, "error"); frame.Error.Code != "REQUEST_ID_CONFLICT" {
		t.Fatal("changed duplicate payload accepted")
	}
	intent.RequestID = "stale"
	writeFrame(t, playerSocket, intent)
	if frame := readFrame(t, playerSocket, "error"); frame.Error.Code != "STALE_STATE" {
		t.Fatal("stale revision was accepted")
	}
	writeFrame(t, playerSocket, lobby.Command{Version: 1, Type: "sync.request", RequestID: "sync"})
	snapshot := readFrame(t, playerSocket, "room.snapshot")
	if !snapshot.Room.Members[1].Ready {
		t.Fatal("rejected commands modified readiness")
	}
}

func TestRoomCodeAttemptsAreRateLimited(t *testing.T) {
	f := newRoomFixture(t, nil)
	cookie := f.guest("Trying codes")
	for range 12 {
		f.request("POST", "/api/v1/rooms/join", lobby.JoinOptions{RoomCode: "INVALIDZZZ", Role: lobby.Player}, cookie, 404)
	}
	f.request("POST", "/api/v1/rooms/join", lobby.JoinOptions{RoomCode: "INVALIDZZZ", Role: lobby.Player}, cookie, 429)
}

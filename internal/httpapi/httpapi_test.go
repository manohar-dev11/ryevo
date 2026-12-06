package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestProbesAndReadiness(t *testing.T) {
	app := New(Options{Logger: quietLogger(), Version: "test"})
	for _, ready := range []bool{false, true, false} {
		app.SetReady(ready)
		for _, path := range []string{"/health", "/health/live", "/ready", "/health/ready"} {
			response := httptest.NewRecorder()
			app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			status, body := http.StatusOK, `"status":"ok"`
			if strings.HasSuffix(path, "ready") {
				status, body = http.StatusOK, `"status":"ready"`
				if !ready {
					status, body = http.StatusServiceUnavailable, `"code":"NOT_READY"`
				}
			}
			if response.Code != status || !strings.Contains(response.Body.String(), body) {
				t.Fatalf("GET %s while ready=%t: %d %s", path, ready, response.Code, response.Body)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("GET %s must disable caching", path)
			}
		}
	}
}

func TestInfo(t *testing.T) {
	app := New(Options{Logger: quietLogger(), Version: "0.1.2-test"})
	result := httptest.NewRecorder()
	app.ServeHTTP(result, httptest.NewRequest(http.MethodGet, "/api/v1/info", nil))
	if result.Code != http.StatusOK || result.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("info response = %d %v", result.Code, result.Header())
	}
	var got info
	if err := json.Unmarshal(result.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "Ryevo" || got.Tagline != "One room. Endless play." || got.Version != "0.1.2-test" ||
		got.APIVersion != "v1" || got.Features.Multiplayer || !strings.Contains(result.Body.String(), `"multiplayer":false`) {
		t.Fatalf("unexpected info: %s", result.Body)
	}
}

func TestAPIErrorsAndSPARouting(t *testing.T) {
	app := New(Options{Logger: quietLogger(), Version: "test", Assets: fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html><main>Ryevo dashboard</main>")},
		"assets/app-123.js": {Data: []byte("console.log('asset');")},
		"favicon.svg":       {Data: []byte("<svg/>")},
		"private.txt":       {Data: []byte("should not be served")},
	}})
	for _, tc := range []struct {
		method, path, accept string
		status               int
		body                 string
	}{
		{"GET", "/", "*/*", 200, "Ryevo dashboard"},
		{"GET", "/discover/board-games", "text/html,application/xhtml+xml", 200, "Ryevo dashboard"},
		{"GET", "/discover/board-games", "application/json", 404, "NOT_FOUND"},
		{"GET", "/discover", "text/html;q=0", 404, "NOT_FOUND"},
		{"GET", "/api", "text/html", 404, "NOT_FOUND"},
		{"GET", "/api/v1/rooms", "text/html", 404, "NOT_FOUND"},
		{"GET", "/ws/v1/rooms/example", "text/html", 404, "NOT_FOUND"},
		{"GET", "/health/missing", "text/html", 404, "NOT_FOUND"},
		{"GET", "/assets/app-123.js", "*/*", 200, "console.log"},
		{"GET", "/assets/", "text/html", 404, "NOT_FOUND"},
		{"GET", "/assets/missing.js", "text/html", 404, "NOT_FOUND"},
		{"GET", "/favicon.svg", "*/*", 200, "<svg/>"},
		{"GET", "/private.txt", "text/html", 404, "NOT_FOUND"},
		{"POST", "/api/v1/info", "text/html", 405, "METHOD_NOT_ALLOWED"},
		{"POST", "/discover", "text/html", 404, "NOT_FOUND"},
	} {
		t.Run(tc.method+" "+tc.path+" "+tc.accept, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, nil)
			request.Header.Set("Accept", tc.accept)
			result := httptest.NewRecorder()
			app.ServeHTTP(result, request)
			if result.Code != tc.status || !strings.Contains(result.Body.String(), tc.body) {
				t.Fatalf("status=%d body=%s", result.Code, result.Body)
			}
			if tc.status >= 400 && (!strings.HasPrefix(result.Header().Get("Content-Type"), "application/json") ||
				!strings.Contains(result.Body.String(), result.Header().Get("X-Request-ID"))) {
				t.Fatalf("expected structured error with response request ID: %s", result.Body)
			}
			if tc.status == 405 && result.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("Allow = %q", result.Header().Get("Allow"))
			}
			if tc.path == "/assets/app-123.js" && !strings.Contains(result.Header().Get("Cache-Control"), "immutable") {
				t.Fatalf("hashed asset cache policy = %q", result.Header().Get("Cache-Control"))
			}
		})
	}
}

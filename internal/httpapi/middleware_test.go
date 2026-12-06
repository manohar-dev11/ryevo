package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIDAndLog(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	var received []string
	handler := withRequestLogAndRecovery(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = append(received, requestID(r))
		w.WriteHeader(http.StatusNoContent)
	}))
	for range 2 {
		r := httptest.NewRequest(http.MethodGet, "/health?private=redaction-fixture", nil)
		r.Header.Set("X-Request-ID", "externally-chosen-id")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		if id := response.Header().Get("X-Request-ID"); id == "" || id == "externally-chosen-id" || id != received[len(received)-1] {
			t.Fatalf("response ID %q, handler IDs %v", id, received)
		}
	}
	if received[0] == received[1] || !strings.Contains(logs.String(), `"status":204`) ||
		!strings.Contains(logs.String(), received[0]) || strings.Contains(logs.String(), "redaction-fixture") {
		t.Fatalf("incorrect request logs: %s", &logs)
	}
}

func TestPanicRecovery(t *testing.T) {
	var logs bytes.Buffer
	handler := withRequestLogAndRecovery(slog.New(slog.NewJSONHandler(&logs, nil)), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "10")
		panic("private panic contents")
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != 500 || response.Header().Get("Content-Length") != "" ||
		!strings.Contains(response.Body.String(), `"code":"INTERNAL_ERROR"`) ||
		!strings.Contains(response.Body.String(), response.Header().Get("X-Request-ID")) {
		t.Fatalf("panic response %d %s", response.Code, response.Body)
	}
	if strings.Contains(response.Body.String()+logs.String(), "private panic contents") || !strings.Contains(logs.String(), "http handler panic") {
		t.Fatalf("incorrect panic logging: %s", &logs)
	}
}

func TestPanicAfterHeadersAbortsResponse(t *testing.T) {
	handler := withRequestLogAndRecovery(quietLogger(), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("partial"))
		panic("after write")
	}))
	response := httptest.NewRecorder()
	defer func() {
		if recovered := recover(); recovered != http.ErrAbortHandler || response.Body.String() != "partial" {
			t.Fatalf("expected abort after committing headers: %v %q", recovered, response.Body)
		}
	}()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
}

func TestCORS(t *testing.T) {
	const local = "http://localhost:5173"
	for _, tc := range []struct {
		name, origin, method, preflightMethod, headers string
		configured                                     bool
		status                                         int
		allowed                                        bool
	}{
		{"allowed origin", local, "GET", "", "", true, 200, true},
		{"unknown origin", "http://localhost:9999", "GET", "", "", true, 200, false},
		{"CORS disabled", local, "GET", "", "", false, 200, false},
		{"valid preflight", local, "OPTIONS", "GET", "accept, content-type", true, 204, true},
		{"untrusted preflight", "http://third-party.test", "OPTIONS", "GET", "", true, 403, false},
		{"write preflight", local, "OPTIONS", "POST", "", true, 403, false},
		{"unsupported header", local, "OPTIONS", "GET", "authorization", true, 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := Options{Logger: quietLogger()}
			if tc.configured {
				options.CORSOrigins = []string{local}
			}
			r := httptest.NewRequest(tc.method, "/api/v1/info", nil)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Access-Control-Request-Method", tc.preflightMethod)
			r.Header.Set("Access-Control-Request-Headers", tc.headers)
			result := httptest.NewRecorder()
			New(options).ServeHTTP(result, r)
			origin := result.Header().Get("Access-Control-Allow-Origin")
			if result.Code != tc.status || (tc.allowed && origin != local) || (!tc.allowed && origin != "") ||
				result.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Fatalf("CORS = %d, %v", result.Code, result.Header())
			}
		})
	}
}

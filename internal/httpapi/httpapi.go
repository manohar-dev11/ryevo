package httpapi

import (
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"sync/atomic"
)

type Options struct {
	Logger      *slog.Logger
	Version     string
	CORSOrigins []string
	Assets      fs.FS
	Multiplayer *Multiplayer
}

type App struct {
	ready   atomic.Bool
	handler http.Handler
}

func New(options Options) *App {
	app := &App{}
	mux := http.NewServeMux()
	health := getOnly(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, probe{Status: "ok"})
	})
	ready := getOnly(func(w http.ResponseWriter, r *http.Request) {
		if !app.ready.Load() {
			writeError(w, r, http.StatusServiceUnavailable, "NOT_READY", "Ryevo is not ready to accept traffic.")
			return
		}
		writeJSON(w, http.StatusOK, probe{Status: "ready"})
	})
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/health/live", health)
	mux.HandleFunc("/ready", ready)
	mux.HandleFunc("/health/ready", ready)
	available := features{Multiplayer: options.Multiplayer != nil}
	publicOrigin := ""
	if options.Multiplayer != nil {
		available.AlphaAccessRequired = options.Multiplayer.alphaAccessCode != ""
		publicOrigin = options.Multiplayer.publicOrigin
		options.Multiplayer.register(mux)
	}
	mux.HandleFunc("/api/v1/info", getOnly(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, info{
			Name: "Ryevo", Tagline: "One room. Endless play.", Version: options.Version,
			APIVersion: "v1", Features: available,
		})
	}))
	mux.HandleFunc("/", staticFiles(options.Assets))
	app.handler = withRequestLogAndRecovery(options.Logger, withCORS(options.CORSOrigins, withPublicHTTPS(publicOrigin, mux)))
	return app
}

func (app *App) SetReady(ready bool) {
	app.ready.Store(ready)
}

func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	app.handler.ServeHTTP(w, r)
}

type probe struct {
	Status string `json:"status"`
}

type info struct {
	Name       string   `json:"name"`
	Tagline    string   `json:"tagline"`
	Version    string   `json:"version"`
	APIVersion string   `json:"apiVersion"`
	Features   features `json:"features"`
}

type features struct {
	Multiplayer         bool `json:"multiplayer"`
	AlphaAccessRequired bool `json:"alphaAccessRequired,omitempty"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, status, struct {
		Error errorBody `json:"error"`
	}{Error: errorBody{Code: code, Message: message, RequestID: requestID(r)}})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, r, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use GET or HEAD for this endpoint.")
			return
		}
		next(w, r)
	}
}

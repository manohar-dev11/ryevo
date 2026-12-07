//go:build ryevo_testgames

package main

import (
	"encoding/base64"
	"log/slog"
	"net"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"testing"

	"ryevo/internal/config"
)

// TestAlphaBrowserServer serves the built frontend and production games through
// a loopback TLS proxy. The guest store is isolated in memory for this fixture.
func TestAlphaBrowserServer(t *testing.T) {
	dist := os.Getenv("RYEVO_ALPHA_TEST_DIST")
	if dist == "" {
		t.Skip("requires the Playwright alpha bundle")
	}
	const origin = "https://127.0.0.1:18443"
	cfg, err := config.Load(func(key string) string {
		return map[string]string{
			"RYEVO_ENV":               "test",
			"RYEVO_HTTP_ADDR":         "127.0.0.1:18440",
			"RYEVO_STATIC_DIR":        dist,
			"RYEVO_ALPHA_ACCESS_CODE": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		}[key]
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg.PublicOrigin, cfg.Origins = origin, []string{origin}

	logger := slog.New(slog.DiscardHandler)
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: cfg.HTTPAddress})
	proxy.ErrorLog = slog.NewLogLogger(logger.Handler(), slog.LevelError)
	edge := httptest.NewUnstartedServer(proxy)
	_ = edge.Listener.Close()
	edge.Listener, err = net.Listen("tcp", "127.0.0.1:18443")
	if err != nil {
		t.Fatal(err)
	}
	edge.StartTLS()
	t.Cleanup(edge.Close)
	if err := run(t.Context(), cfg, logger, productionGames()); err != nil {
		t.Fatal(err)
	}
}

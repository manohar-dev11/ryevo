//go:build ryevo_testgames

package main

import (
	"log/slog"
	"net"
	"os"
	"testing"

	"ryevo/internal/config"
	"ryevo/internal/game"
	"ryevo/internal/gametest"
)

// TestBrowserGameServer is the real app wired to test rules and an isolated store.
func TestBrowserGameServer(t *testing.T) {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	host, _, err := net.SplitHostPort(cfg.HTTPAddress)
	if err != nil || !net.ParseIP(host).IsLoopback() || cfg.Environment != "test" ||
		cfg.SQLitePath != ":memory:" || cfg.DatabaseURL != "" {
		t.Fatal("browser fixtures require a loopback test server and an in-memory database")
	}
	games := game.MustRegistry(append(developmentRegistrations(), gametest.Registrations()...)...)
	if err := run(t.Context(), cfg, slog.New(slog.NewTextHandler(os.Stdout, nil)), games); err != nil {
		t.Fatal(err)
	}
}

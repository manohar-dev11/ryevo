package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/config"
	"ryevo/internal/game"
	"ryevo/internal/games/boards"

	"ryevo/internal/games/dots"

	"ryevo/internal/games/memory"
	"ryevo/internal/games/ramudusita"
	"ryevo/internal/games/rps"
	"ryevo/internal/games/sos"
	"ryevo/internal/games/trivia"
	"ryevo/internal/games/typing"
	"ryevo/internal/games/wordchain"
	"ryevo/internal/guest"
	"ryevo/internal/httpapi"
	"ryevo/internal/lobby"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		if err := checkReady(cfg.HTTPAddress); err != nil {
			logger.Error("readiness check failed", "error", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 1 {
		logger.Error("usage: ryevo [healthcheck]")
		os.Exit(1)
	}
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = run(ctx, cfg, logger, productionGames())
	stop()
	if err != nil {
		logger.Error("server stopped with an error", "error", err)
		os.Exit(1)
	}
}

func productionGames() *game.Registry {
	return game.MustRegistry(productionRegistrations()...)
}

func productionRegistrations() []game.Registration {
	quiz, err := trivia.New()
	if err != nil {
		panic(err)
	}
	return []game.Registration{
		boards.TicTacToe().Registration(),
		boards.FourInARow().Registration(),
		quiz.Registration(),
		sos.Rules{}.Registration(),
		dots.Rules{}.Registration(),
		rps.Rules{}.Registration(),
		wordchain.Rules{}.Registration(),
		memory.Rules{}.Registration(),
		typing.Rules{}.Registration(),
		game.CatalogOnly("chess", "Chess", 2, 2, game.ComingSoon),
		game.CatalogOnly("ludo", "Ludo", 2, 4, game.ComingSoon),
		game.CatalogOnly("draw-and-guess", "Draw and Guess", 3, 12, game.ComingSoon),
		ramudusita.Rules{}.Registration(),
	}
}

func run(ctx context.Context, cfg config.Config, logger *slog.Logger, games *game.Registry) error {
	var assets fs.FS
	if cfg.StaticDir != "" {
		root, err := os.OpenRoot(cfg.StaticDir)
		if err != nil {
			return fmt.Errorf("open frontend directory: %w", err)
		}
		defer root.Close()
		index, err := root.Open("index.html")
		if err != nil {
			return fmt.Errorf("open frontend index: %w", err)
		}
		stat, err := index.Stat()
		index.Close()
		if err != nil || !stat.Mode().IsRegular() || stat.Size() == 0 {
			return fmt.Errorf("frontend index.html must be a readable, nonempty file")
		}
		assets = root.FS()
	}
	options := httpapi.Options{Logger: logger, Version: cfg.Version, CORSOrigins: cfg.CORSOrigins, Assets: assets}
	if len(cfg.SessionKey) != 0 {
		startup, cancel := context.WithTimeout(ctx, 10*time.Second)
		sessions, err := guest.Open(startup, cfg.SQLitePath, cfg.DatabaseURL, cfg.SessionKey)
		cancel()
		if err != nil {
			return errors.New("could not initialize guest storage; check the configured database and access")
		}
		defer sessions.Close()
		roomOptions := lobby.Options{Grace: cfg.Grace, Idle: cfg.RoomIdle, Games: games}
		if cfg.PublicOrigin != "" {
			roomOptions.MaxRooms = 16
		}
		if cfg.Environment == "production" {
			roomOptions.ComputerSearchPerSecond = bot.ProductionSearchPerSecond
		}
		rooms := lobby.NewRegistry(roomOptions)
		defer rooms.Close()
		maintenance, stop := context.WithCancel(ctx)
		defer stop()
		go cleanSessions(maintenance, sessions, logger)
		options.Multiplayer = httpapi.NewMultiplayer(sessions, rooms, httpapi.MultiplayerOptions{
			Origins: cfg.Origins, PublicOrigin: cfg.PublicOrigin, AlphaAccessCode: cfg.AlphaAccessCode,
		})
	}
	app := httpapi.New(options)
	server := &http.Server{
		Handler: app, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10,
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	listener, err := net.Listen("tcp", cfg.HTTPAddress)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	app.SetReady(true)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	logger.Info("ryevo listening", "address", listener.Addr().String(), "environment", cfg.Environment)
	select {
	case err := <-done:
		app.SetReady(false)
		return err
	case <-ctx.Done():
		app.SetReady(false)
		logger.Info("draining HTTP server")
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		return errors.Join(err, server.Close())
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func cleanSessions(ctx context.Context, sessions *guest.Store, logger *slog.Logger) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		cleanup, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := sessions.DeleteExpired(cleanup, time.Now())
		cancel()
		if err != nil && ctx.Err() == nil {
			logger.Warn("guest session cleanup failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func checkReady(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	client := http.Client{
		Timeout: 2 * time.Second, Transport: &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Get("http://" + net.JoinHostPort(host, port) + "/ready")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("readiness endpoint returned HTTP %d", response.StatusCode)
	}
	return nil
}

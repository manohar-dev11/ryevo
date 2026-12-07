package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment string
	HTTPAddress string
	LogLevel    slog.Level
	Version     string
	StaticDir   string
	CORSOrigins []string
	Origins     []string
	SQLitePath  string
	DatabaseURL string
	SessionKey  []byte
	Grace       time.Duration
	RoomIdle    time.Duration
}

func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Environment: valueOr(getenv, "RYEVO_ENV", "development"),
		Version:     valueOr(getenv, "RYEVO_VERSION", "0.1.0-dev"),
		StaticDir:   strings.TrimSpace(getenv("RYEVO_STATIC_DIR")),
	}
	defaultAddress := "127.0.0.1:8080"
	switch cfg.Environment {
	case "development", "test":
	case "production":
		defaultAddress = ":8080"
		if cfg.StaticDir == "" {
			return Config{}, fmt.Errorf("RYEVO_STATIC_DIR is required in production")
		}
	default:
		return Config{}, fmt.Errorf("RYEVO_ENV must be development, test, or production")
	}
	cfg.HTTPAddress = valueOr(getenv, "RYEVO_HTTP_ADDR", defaultAddress)
	_, port, err := net.SplitHostPort(cfg.HTTPAddress)
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || portErr != nil || portNumber == 0 {
		return Config{}, fmt.Errorf("RYEVO_HTTP_ADDR must be a listen address with a port from 1 to 65535")
	}
	level := strings.ToUpper(valueOr(getenv, "RYEVO_LOG_LEVEL", "INFO"))
	switch level {
	case "DEBUG", "INFO", "WARN", "ERROR":
		if err := cfg.LogLevel.UnmarshalText([]byte(level)); err != nil {
			return Config{}, fmt.Errorf("parse RYEVO_LOG_LEVEL: %w", err)
		}
	default:
		return Config{}, fmt.Errorf("RYEVO_LOG_LEVEL must be DEBUG, INFO, WARN, or ERROR")
	}
	if origins := strings.TrimSpace(getenv("RYEVO_CORS_ORIGINS")); origins != "" {
		if cfg.Environment != "development" {
			return Config{}, fmt.Errorf("RYEVO_CORS_ORIGINS is available only in development")
		}
		for _, item := range strings.Split(origins, ",") {
			origin := strings.TrimSpace(item)
			u, err := url.Parse(origin)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
				u.User != nil || origin != u.Scheme+"://"+u.Host || strings.Contains(u.Host, "*") {
				return Config{}, fmt.Errorf("RYEVO_CORS_ORIGINS must contain exact HTTP origins")
			}
			cfg.CORSOrigins = append(cfg.CORSOrigins, origin)
		}
	}
	if err := cfg.loadMultiplayer(getenv); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg *Config) loadMultiplayer(getenv func(string) string) error {
	cfg.DatabaseURL = strings.TrimSpace(getenv("RYEVO_DATABASE_URL"))
	if cfg.Environment == "production" && cfg.DatabaseURL == "" {
		return nil // The foundation image can still run as a dashboard preview.
	}
	if cfg.DatabaseURL != "" {
		u, err := url.Parse(cfg.DatabaseURL)
		if cfg.Environment != "production" || err != nil || u.Hostname() == "" || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
			return fmt.Errorf("RYEVO_DATABASE_URL must be a PostgreSQL URL in production")
		}
	} else {
		fallback := "data/ryevo.sqlite"
		if cfg.Environment == "test" {
			fallback = ":memory:"
		}
		cfg.SQLitePath = valueOr(getenv, "RYEVO_SQLITE_PATH", fallback)
	}
	if origin := strings.TrimSpace(getenv("RYEVO_PUBLIC_ORIGIN")); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || u.Hostname() == "" || u.User != nil || origin != u.Scheme+"://"+u.Host || strings.Contains(u.Host, "*") {
			return fmt.Errorf("RYEVO_PUBLIC_ORIGIN must be an exact browser origin")
		}
		if cfg.Environment == "production" && u.Scheme != "https" {
			return fmt.Errorf("RYEVO_PUBLIC_ORIGIN must use HTTPS in production")
		}
		if cfg.Environment != "production" && (u.Scheme != "http" || !loopback(u.Hostname())) {
			return fmt.Errorf("development and test origins must use loopback HTTP")
		}
		cfg.Origins = []string{origin}
	} else if cfg.Environment == "production" {
		return fmt.Errorf("RYEVO_PUBLIC_ORIGIN is required for production multiplayer")
	} else {
		_, port, _ := net.SplitHostPort(cfg.HTTPAddress)
		cfg.Origins = []string{"http://127.0.0.1:5173", "http://localhost:5173", "http://127.0.0.1:" + port, "http://localhost:" + port}
	}
	if cfg.Environment != "production" {
		host, _, _ := net.SplitHostPort(cfg.HTTPAddress)
		if !loopback(host) {
			return fmt.Errorf("multiplayer development and test must listen on loopback")
		}
	}
	if key := strings.TrimSpace(getenv("RYEVO_SESSION_KEY")); key != "" {
		decoded, err := base64.StdEncoding.DecodeString(key)
		if err != nil || len(decoded) != 32 {
			return fmt.Errorf("RYEVO_SESSION_KEY must contain 32 base64-encoded bytes")
		}
		cfg.SessionKey = decoded
	} else if cfg.Environment == "production" {
		return fmt.Errorf("RYEVO_SESSION_KEY is required for production multiplayer")
	} else {
		cfg.SessionKey = make([]byte, 32)
		_, _ = rand.Read(cfg.SessionKey)
	}
	var err error
	cfg.Grace, err = duration(getenv, "RYEVO_RECONNECT_GRACE", "60s", 250*time.Millisecond, 5*time.Minute)
	if err != nil {
		return err
	}
	cfg.RoomIdle, err = duration(getenv, "RYEVO_ROOM_IDLE", "30m", cfg.Grace, 2*time.Hour)
	return err
}

func loopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func duration(getenv func(string) string, name, fallback string, minValue, maxValue time.Duration) (time.Duration, error) {
	value, err := time.ParseDuration(valueOr(getenv, name, fallback))
	if err != nil || value < minValue || value > maxValue {
		return 0, fmt.Errorf("%s must be a duration between %s and %s", name, minValue, maxValue)
	}
	return value, nil
}

func valueOr(getenv func(string) string, key, fallback string) string {
	if value := strings.TrimSpace(getenv(key)); value != "" {
		return value
	}
	return fallback
}

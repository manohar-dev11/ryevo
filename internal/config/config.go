package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type Config struct {
	Environment string
	HTTPAddress string
	LogLevel    slog.Level
	Version     string
	StaticDir   string
	CORSOrigins []string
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
	return cfg, nil
}

func valueOr(getenv func(string) string, key, fallback string) string {
	if value := strings.TrimSpace(getenv(key)); value != "" {
		return value
	}
	return fallback
}

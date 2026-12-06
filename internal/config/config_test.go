package config

import (
	"log/slog"
	"slices"
	"strings"
	"testing"
)

func from(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(from(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Environment != "development" || cfg.HTTPAddress != "127.0.0.1:8080" || cfg.LogLevel != slog.LevelInfo ||
		cfg.Version != "0.1.0-dev" || cfg.StaticDir != "" || len(cfg.CORSOrigins) != 0 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestOverrides(t *testing.T) {
	cfg, err := Load(from(map[string]string{
		"RYEVO_HTTP_ADDR":    "[::1]:9090",
		"RYEVO_LOG_LEVEL":    "debug",
		"RYEVO_VERSION":      " 0.1.2 ",
		"RYEVO_STATIC_DIR":   "web/dist",
		"RYEVO_CORS_ORIGINS": " http://localhost:5173, https://dev.example.test ",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddress != "[::1]:9090" || cfg.LogLevel != slog.LevelDebug || cfg.Version != "0.1.2" ||
		cfg.StaticDir != "web/dist" || !slices.Equal(cfg.CORSOrigins, []string{"http://localhost:5173", "https://dev.example.test"}) {
		t.Fatalf("unexpected overrides: %+v", cfg)
	}
}

func TestProductionDefaults(t *testing.T) {
	cfg, err := Load(from(map[string]string{"RYEVO_ENV": "production", "RYEVO_STATIC_DIR": "web/dist"}))
	if err != nil || cfg.HTTPAddress != ":8080" {
		t.Fatalf("config = %+v, error = %v", cfg, err)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]string
		field  string
	}{
		{"bad environment", map[string]string{"RYEVO_ENV": "other"}, "RYEVO_ENV"},
		{"missing production bundle", map[string]string{"RYEVO_ENV": "production"}, "RYEVO_STATIC_DIR"},
		{"production CORS", map[string]string{"RYEVO_ENV": "production", "RYEVO_STATIC_DIR": "web/dist", "RYEVO_CORS_ORIGINS": "http://localhost:5173"}, "RYEVO_CORS_ORIGINS"},
		{"address without port", map[string]string{"RYEVO_HTTP_ADDR": "localhost"}, "RYEVO_HTTP_ADDR"},
		{"port out of range", map[string]string{"RYEVO_HTTP_ADDR": "127.0.0.1:65536"}, "RYEVO_HTTP_ADDR"},
		{"unknown level", map[string]string{"RYEVO_LOG_LEVEL": "trace"}, "RYEVO_LOG_LEVEL"},
		{"wildcard origin", map[string]string{"RYEVO_CORS_ORIGINS": "https://*.example.test"}, "RYEVO_CORS_ORIGINS"},
		{"origin with path", map[string]string{"RYEVO_CORS_ORIGINS": "http://localhost:5173/path"}, "RYEVO_CORS_ORIGINS"},
		{"origin with user info", map[string]string{"RYEVO_CORS_ORIGINS": "http://user@localhost:5173"}, "RYEVO_CORS_ORIGINS"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(from(tc.values))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("error = %v, expected validation for %s", err, tc.field)
			}
		})
	}
}

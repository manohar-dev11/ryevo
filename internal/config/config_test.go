package config

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"maps"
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
		cfg.Version != ReleaseVersion || cfg.StaticDir != "" || len(cfg.CORSOrigins) != 0 {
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
	if err != nil || cfg.HTTPAddress != "0.0.0.0:8080" || len(cfg.SessionKey) != 0 {
		t.Fatalf("config = %+v, error = %v", cfg, err)
	}
}

func TestRenderProductionConfiguration(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)
	code := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	values := map[string]string{
		"RENDER": "true", "RENDER_EXTERNAL_URL": "https://ryevo-alpha.onrender.com",
		"PORT": "11890", "RYEVO_HTTP_ADDR": "127.0.0.1:8080",
		"RYEVO_ENV": "production", "RYEVO_STATIC_DIR": "/app/web",
		"RYEVO_DATABASE_URL": "postgres://fixture:fixture@database/ryevo",
		"RYEVO_SESSION_KEY":  base64.StdEncoding.EncodeToString(key), "RYEVO_ALPHA_ACCESS_CODE": code,
	}
	cfg, err := Load(from(values))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddress != "0.0.0.0:11890" || cfg.PublicOrigin != values["RENDER_EXTERNAL_URL"] ||
		!slices.Equal(cfg.Origins, []string{cfg.PublicOrigin}) || cfg.SQLitePath != "" ||
		cfg.AlphaAccessCode != code || bytes.Equal(cfg.SessionKey, key) {
		t.Fatal("Render did not select the public origin, assigned port, PostgreSQL and gated session key")
	}
	restarted, err := Load(from(values))
	if err != nil || !bytes.Equal(restarted.SessionKey, cfg.SessionKey) {
		t.Fatal("gated sessions cannot survive a restart with the same secrets")
	}
	for _, tc := range []struct{ field, value, problem string }{
		{"PORT", "0", "PORT"},
		{"RYEVO_ENV", "development", "RYEVO_ENV"},
		{"RENDER_EXTERNAL_URL", "http://ryevo-alpha.onrender.com", "RENDER_EXTERNAL_URL"},
		{"RENDER_EXTERNAL_URL", "", "RENDER_EXTERNAL_URL"},
		{"RYEVO_PUBLIC_ORIGIN", "https://alpha.example.test/join", "RYEVO_PUBLIC_ORIGIN"},
		{"RYEVO_PUBLIC_ORIGIN", "https://alpha.example.test;", "RYEVO_PUBLIC_ORIGIN"},
		{"RYEVO_DATABASE_URL", "sqlite://fixture/guest.db", "RYEVO_DATABASE_URL"},
		{"RYEVO_DATABASE_URL", "", "RYEVO_DATABASE_URL"},
		{"RYEVO_SESSION_KEY", "", "RYEVO_SESSION_KEY"},
		{"RYEVO_ALPHA_ACCESS_CODE", "weak-code", "RYEVO_ALPHA_ACCESS_CODE"},
	} {
		t.Run(tc.field+"/"+tc.value, func(t *testing.T) {
			settings := maps.Clone(values)
			settings[tc.field] = tc.value
			_, err := Load(from(settings))
			if err == nil || !strings.Contains(err.Error(), tc.problem) {
				t.Fatalf("expected configuration error for %s", tc.problem)
			}
			if tc.value != "" && strings.Contains(err.Error(), tc.value) && tc.value != "0" && tc.value != "development" {
				t.Fatal("configuration error exposed the invalid value")
			}
		})
	}
	delete(values, "PORT")
	values["RYEVO_PUBLIC_ORIGIN"] = "https://alpha.example.test"
	values["RYEVO_ALPHA_ACCESS_CODE"] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))
	rotated, err := Load(from(values))
	if err != nil || rotated.HTTPAddress != "0.0.0.0:10000" || rotated.PublicOrigin != values["RYEVO_PUBLIC_ORIGIN"] ||
		bytes.Equal(rotated.SessionKey, cfg.SessionKey) {
		t.Fatal("expected default port, explicit origin and independent key after rotating the code")
	}
	delete(values, "RYEVO_ALPHA_ACCESS_CODE")
	open, err := Load(from(values))
	if err != nil || open.AlphaAccessCode != "" || !bytes.Equal(open.SessionKey, key) {
		t.Fatal("disabling the code did not restore the ordinary guest verifier")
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

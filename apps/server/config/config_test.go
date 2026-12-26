package config_test

import (
	"testing"

	"github.com/iwwwanow/garden/apps/server/config"
)

func envFrom(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoad_DevelopmentDefaults(t *testing.T) {
	cfg, err := config.Load(envFrom(map[string]string{
		"APP_ENV":    "development",
		"JWT_SECRET": "dev-secret",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != "8080" || cfg.DBPath != "./data/garden.db" || cfg.WorldDBPath != "./data/world.db" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoad_ProductionDefaults(t *testing.T) {
	cfg, err := config.Load(envFrom(map[string]string{
		"APP_ENV":    "production",
		"JWT_SECRET": "01234567890123456789012345678901",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DBPath != "/data/garden.db" {
		t.Fatalf("db path: got %q", cfg.DBPath)
	}
	if cfg.WorldDBPath != "/data/world.db" {
		t.Fatalf("world db path: got %q", cfg.WorldDBPath)
	}
}

func TestLoad_Errors(t *testing.T) {
	cases := map[string]map[string]string{
		"missing app env":    {"JWT_SECRET": "dev-secret"},
		"invalid app env":    {"APP_ENV": "staging", "JWT_SECRET": "dev-secret"},
		"missing jwt secret": {"APP_ENV": "development"},
		"short prod secret":  {"APP_ENV": "production", "JWT_SECRET": "short"},
		"invalid port":       {"APP_ENV": "development", "JWT_SECRET": "dev-secret", "PORT": "abc"},
		"out of range port":  {"APP_ENV": "development", "JWT_SECRET": "dev-secret", "PORT": "70000"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := config.Load(envFrom(env)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

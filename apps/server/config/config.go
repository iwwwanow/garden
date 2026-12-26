package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

type Config struct {
	Host        string
	Port        string
	AppEnv      string
	DBPath      string
	WorldDBPath string
	JWTSecret   string
}

// Load reads and validates configuration from env. It is called once on startup.
func Load(env func(string) string) (Config, error) {
	if env == nil {
		return Config{}, errors.New("env reader is required")
	}

	cfg := Config{
		Host:        strings.TrimSpace(env("HOST")),
		Port:        strings.TrimSpace(env("PORT")),
		AppEnv:      strings.TrimSpace(env("APP_ENV")),
		DBPath:      strings.TrimSpace(env("DB_PATH")),
		WorldDBPath: strings.TrimSpace(env("WORLD_DB_PATH")),
		JWTSecret:   env("JWT_SECRET"),
	}

	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be a valid port number, got %q", cfg.Port)
	}

	switch cfg.AppEnv {
	case EnvDevelopment, EnvProduction:
	case "":
		return Config{}, errors.New("APP_ENV is required (development|production)")
	default:
		return Config{}, fmt.Errorf("APP_ENV must be development or production, got %q", cfg.AppEnv)
	}

	if cfg.DBPath == "" {
		if cfg.AppEnv == EnvProduction {
			cfg.DBPath = "/data/garden.db"
		} else {
			cfg.DBPath = "./data/garden.db"
		}
	}
	if cfg.WorldDBPath == "" {
		if cfg.AppEnv == EnvProduction {
			cfg.WorldDBPath = "/data/world.db"
		} else {
			cfg.WorldDBPath = "./data/world.db"
		}
	}

	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}
	if cfg.AppEnv == EnvProduction && len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 bytes in production")
	}

	return cfg, nil
}

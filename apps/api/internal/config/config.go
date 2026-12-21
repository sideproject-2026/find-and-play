// Package config reads settings from environment variables.
package config

import (
	"errors"
	"os"
)

const localDatabaseURL = "postgres://findandplay:findandplay@localhost:5432/findandplay?sslmode=disable"

type Config struct {
	Env         string // local, staging or production
	Port        string
	DatabaseURL string
}

// Load falls back to the docker-compose database only when APP_ENV is local,
// so a deployed API can never start against the wrong database by accident.
func Load() (Config, error) {
	c := Config{
		Env:         envOr("APP_ENV", "local"),
		Port:        envOr("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if c.DatabaseURL == "" {
		if c.Env != "local" {
			return c, errors.New("DATABASE_URL is required when APP_ENV is not local")
		}
		c.DatabaseURL = localDatabaseURL
	}
	return c, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

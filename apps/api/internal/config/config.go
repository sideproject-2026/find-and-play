// Package config reads settings from environment variables.
package config

import (
	"errors"
	"os"
)

const (
	localDatabaseURL = "postgres://findandplay:findandplay@localhost:5432/findandplay?sslmode=disable"
	localWebOrigin   = "http://localhost:3000"
)

type Config struct {
	Env         string // local, staging or production
	Port        string
	DatabaseURL string

	// ClerkSecretKey may be empty only locally, where the account endpoints are
	// then switched off. WebOrigin is the website that session tokens must be for.
	ClerkSecretKey string
	WebOrigin      string
}

// Load falls back to local defaults only when APP_ENV is local, so a deployed API
// can never start against the wrong database or website by accident.
func Load() (Config, error) {
	c := Config{
		Env:         envOr("APP_ENV", "local"),
		Port:        envOr("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),

		ClerkSecretKey: os.Getenv("CLERK_SECRET_KEY"),
		WebOrigin:      os.Getenv("WEB_ORIGIN"),
	}
	if c.DatabaseURL == "" {
		if c.Env != "local" {
			return c, errors.New("DATABASE_URL is required when APP_ENV is not local")
		}
		c.DatabaseURL = localDatabaseURL
	}
	if c.WebOrigin == "" {
		if c.Env != "local" {
			return c, errors.New("WEB_ORIGIN is required when APP_ENV is not local")
		}
		c.WebOrigin = localWebOrigin
	}
	if c.ClerkSecretKey == "" && c.Env != "local" {
		return c, errors.New("CLERK_SECRET_KEY is required when APP_ENV is not local")
	}
	return c, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

package config

import (
	"fmt"
	"os"
	"time"
)

type App struct {
	HTTP     HTTP
	Database Database
	JWT      JWT
}

type HTTP struct {
	Addr string
}

type Database struct {
	URL string
}

type JWT struct {
	Secret string
	TTL    time.Duration
}

func LoadFromEnv() (App, error) {
	addr := getEnv("HTTP_ADDR", ":8080")
	databaseURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ecoloop?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "ecoloop-dev-secret-change-me")
	jwtTTLRaw := getEnv("JWT_TTL", "24h")

	jwtTTL, err := time.ParseDuration(jwtTTLRaw)
	if err != nil {
		return App{}, fmt.Errorf("parse JWT_TTL: %w", err)
	}
	if jwtTTL <= 0 {
		return App{}, fmt.Errorf("JWT_TTL must be > 0")
	}

	return App{
		HTTP:     HTTP{Addr: addr},
		Database: Database{URL: databaseURL},
		JWT: JWT{
			Secret: jwtSecret,
			TTL:    jwtTTL,
		},
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

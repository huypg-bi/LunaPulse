// Package config loads server settings from the environment (and .env).
package config

import (
	"errors"
	"fmt"
	"os"
	"time"
	_ "time/tzdata" // timezone database for hosts without one (Windows, slim images)

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	Host           string
	Port           string
	APIAccessToken string
	Location       *time.Location

	GeminiAPIKey string
	GeminiAPIURL string
	GeminiModel  string
}

func Load() (Config, error) {
	// A missing .env is fine: production sets real environment variables.
	_ = godotenv.Load()

	cfg := Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Host:           os.Getenv("HOST"),
		Port:           getOr("PORT", "8080"),
		APIAccessToken: os.Getenv("API_ACCESS_TOKEN"),
		GeminiAPIKey:   os.Getenv("GEMINI_API_KEY"),
		GeminiAPIURL:   os.Getenv("GEMINI_API_URL"),
		GeminiModel:    os.Getenv("GEMINI_MODEL"),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required (see server/.env.example)")
	}

	tz := getOr("APP_TIMEZONE", "Asia/Ho_Chi_Minh")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return cfg, fmt.Errorf("APP_TIMEZONE %q: %w", tz, err)
	}
	cfg.Location = loc
	return cfg, nil
}

func getOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

package infra

import (
	"os"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string
	RoundTTL    time.Duration
	WebDir      string
}

func Load() Config {
	ttl, err := time.ParseDuration(env("ROUND_TTL", "1h"))
	if err != nil {
		ttl = time.Hour
	}
	return Config{
		Port:        env("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RoundTTL:    ttl,
		WebDir:      env("WEB_DIR", "web"),
	}
}

const CleanupInterval = 5 * time.Minute

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

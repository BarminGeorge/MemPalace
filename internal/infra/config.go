package infra

import (
	"os"
	"strconv"
	"time"
)

// Config holds env-driven settings.
type Config struct {
	Port        string
	DatabaseURL string
	RoundTTL    time.Duration
	WebDir      string
}

// Load reads PORT, DATABASE_URL, ROUND_TTL, WEB_DIR with MVP defaults.
func Load() Config {
	port := getenv("PORT", "8080")
	dbURL := os.Getenv("DATABASE_URL")
	ttl := getenv("ROUND_TTL", "1h")
	d, err := time.ParseDuration(ttl)
	if err != nil {
		d = time.Hour
	}
	return Config{
		Port:        port,
		DatabaseURL: dbURL,
		RoundTTL:    d,
		WebDir:      getenv("WEB_DIR", "web"),
	}
}

// CleanupInterval is the janitor tick (spec: every 5 min).
const CleanupInterval = 5 * time.Minute

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

var _ = strconv.Itoa // keep stdlib import surface minimal if extended

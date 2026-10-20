package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"mempalace/internal/domain/game"
)

func applyEnv(cfg *Config) {
	lim := &cfg.Limits
	cfg.Port = env("PORT", cfg.Port)
	cfg.MetricsPort = env("METRICS_PORT", cfg.MetricsPort)
	if raw, ok := os.LookupEnv("DATABASE_URL"); ok {
		cfg.DatabaseURL = strings.TrimSpace(raw)
	}
	cfg.RoundTTL = envDuration("ROUND_TTL", cfg.RoundTTL)
	cfg.WebDir = env("WEB_DIR", cfg.WebDir)
	cfg.MigrationsDir = env("MIGRATIONS_DIR", cfg.MigrationsDir)
	cfg.CleanupInterval = envDuration("CLEANUP_INTERVAL", cfg.CleanupInterval)
	cfg.ReadTimeout = envDuration("HTTP_READ_TIMEOUT", cfg.ReadTimeout)
	cfg.WriteTimeout = envDuration("HTTP_WRITE_TIMEOUT", cfg.WriteTimeout)
	cfg.ShutdownTimeout = envDuration("SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout)
	cfg.JanitorEnabled = envBool("JANITOR_ENABLED", cfg.JanitorEnabled)

	lim.MinLength = envInt("MIN_LENGTH", lim.MinLength)
	lim.MaxLength = envInt("MAX_LENGTH", lim.MaxLength)
	lim.MinMemorizeSec = envInt("MIN_MEMORIZE_SEC", lim.MinMemorizeSec)
	lim.MaxMemorizeSec = envInt("MAX_MEMORIZE_SEC", lim.MaxMemorizeSec)
	if value, ok := lookup("DEFAULT_TYPE"); ok {
		lim.DefaultType = game.Type(value)
	}
	lim.DefaultLength = envInt("DEFAULT_LENGTH", lim.DefaultLength)
	lim.DefaultMemorizeSec = envInt("DEFAULT_MEMORIZE_SEC", lim.DefaultMemorizeSec)
	lim.NumbersDomain = envInt("NUMBERS_DOMAIN", lim.NumbersDomain)
	lim.Palette = envList("PALETTE", lim.Palette)
	lim.CardRanks = envList("CARD_RANKS", lim.CardRanks)
	lim.CardSuits = envList("CARD_SUITS", lim.CardSuits)

	cfg.GoogleClientID = env("GOOGLE_CLIENT_ID", cfg.GoogleClientID)
	cfg.GoogleClientSecret = env("GOOGLE_CLIENT_SECRET", cfg.GoogleClientSecret)
	cfg.GitHubClientID = env("GITHUB_CLIENT_ID", cfg.GitHubClientID)
	cfg.GitHubClientSecret = env("GITHUB_CLIENT_SECRET", cfg.GitHubClientSecret)
	cfg.OAuthBaseURL = env("OAUTH_BASE_URL", cfg.OAuthBaseURL)
	cfg.SessionSecret = env("SESSION_SECRET", cfg.SessionSecret)
	cfg.Env = env("ENV", cfg.Env)
	cfg.SessionTTL = envDuration("SESSION_TTL", cfg.SessionTTL)
	cfg.SessionSliding = envDuration("SESSION_SLIDING", cfg.SessionSliding)
	cfg.SessionAbsolute = envDuration("SESSION_ABSOLUTE", cfg.SessionAbsolute)
}

func lookup(key string) (string, bool) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", false
	}
	return value, true
}

func env(key, fallback string) string {
	if value, ok := lookup(key); ok {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func envDuration(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func envList(key string, fallback []string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

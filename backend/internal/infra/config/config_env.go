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
	cfg.OTLPEndpoint = env("OTEL_EXPORTER_OTLP_ENDPOINT", cfg.OTLPEndpoint)
	cfg.OTLPInsecure = envBool("OTEL_EXPORTER_OTLP_INSECURE", cfg.OTLPInsecure)
	cfg.OTELDisabled = envBool("OTEL_SDK_DISABLED", cfg.OTELDisabled)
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

func envValue[T any](key string, fallback T, parse func(string) (T, error)) T {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := parse(raw)
	if err != nil {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	return envValue(key, fallback, strconv.Atoi)
}

func envDuration(key string, fallback time.Duration) time.Duration {
	return envValue(key, fallback, time.ParseDuration)
}

func envBool(key string, fallback bool) bool {
	return envValue(key, fallback, strconv.ParseBool)
}

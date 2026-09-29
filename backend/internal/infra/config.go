// Package infra adapts the outside world to the service ports: layered
// config, crypto randomness, TTL cleanup, the PostgreSQL-backed helpers,
// and a test-only memory store. Business rules arrive via domain.Limits
// and are never decided here.
package infra

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mempalace/internal/domain"
)

// Config is the full runtime configuration. Precedence (lowest first):
// built-in defaults < appsettings.json < environment variables.
// See appsettings.json and .env.example. Nothing requires recompiling.
type Config struct {
	Port          string
	DatabaseURL   string
	RoundTTL      time.Duration
	WebDir        string
	MigrationsDir string

	CleanupInterval time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	// ShutdownTimeout bounds graceful drain on SIGTERM; JanitorEnabled
	// selects the leader-only cleanup replica.
	ShutdownTimeout time.Duration
	JanitorEnabled  bool

	Limits domain.Limits

	// Auth. Empty client IDs disable the provider.
	GoogleClientID     string
	GoogleClientSecret string
	GitHubClientID     string
	GitHubClientSecret string
	OAuthBaseURL       string
	SessionSecret      string
	Env                string
	SessionTTL         time.Duration
	SessionSliding     time.Duration
	SessionAbsolute    time.Duration

	// Source is the config file that was applied, or "(built-in defaults)".
	Source string
}

// configFile mirrors appsettings.json. Pointers distinguish "key absent"
// (keep current value) from explicit values; durations are strings ("1h").
type configFile struct {
	Port             *string     `json:"port"`
	DatabaseURL      *string     `json:"databaseUrl"`
	RoundTTL         *string     `json:"roundTtl"`
	WebDir           *string     `json:"webDir"`
	MigrationsDir    *string     `json:"migrationsDir"`
	CleanupInterval  *string     `json:"cleanupInterval"`
	HTTPReadTimeout  *string     `json:"httpReadTimeout"`
	HTTPWriteTimeout *string     `json:"httpWriteTimeout"`
	Env              *string     `json:"env"`
	SessionTTL       *string     `json:"sessionTtl"`
	SessionSliding   *string     `json:"sessionSliding"`
	SessionAbsolute  *string     `json:"sessionAbsolute"`
	Limits           *limitsFile `json:"limits"`
}

type limitsFile struct {
	MinLength          *int     `json:"minLength"`
	MaxLength          *int     `json:"maxLength"`
	MinMemorizeSec     *int     `json:"minMemorizeSec"`
	MaxMemorizeSec     *int     `json:"maxMemorizeSec"`
	DefaultType        *string  `json:"defaultType"`
	DefaultLength      *int     `json:"defaultLength"`
	DefaultMemorizeSec *int     `json:"defaultMemorizeSec"`
	NumbersDomain      *int     `json:"numbersDomain"`
	Palette            []string `json:"palette"`
	CardRanks          []string `json:"cardRanks"`
	CardSuits          []string `json:"cardSuits"`
}

// Load builds Config from built-in defaults, then the config file, then
// environment. Bad file values warn on stderr and fall back; limits are
// sanitized so the service never breaks.
func Load() Config {
	cfg := Config{
		Port:            "8080",
		RoundTTL:        time.Hour,
		WebDir:          "web",
		MigrationsDir:   "migrations",
		CleanupInterval: 5 * time.Minute,
		ReadTimeout:     10 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		JanitorEnabled:  true,
		Limits:          domain.DefaultLimits(),
		Source:          "(built-in defaults)",
		SessionTTL:      7 * 24 * time.Hour,
		SessionSliding:  24 * time.Hour,
		SessionAbsolute: 30 * 24 * time.Hour,
		Env:             "prod",
	}
	if path := resolveConfigPath(); path != "" {
		fc, err := readConfigFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: config %q ignored: %v\n", path, err)
		} else {
			fc.apply(&cfg)
			cfg.Source = path
		}
	}
	applyEnv(&cfg)
	cfg.Limits = cfg.Limits.Sanitized()
	return cfg
}

// resolveConfigPath returns the file to load: $APPSETTINGS, then
// ./appsettings.json, then ../../appsettings.json (dev: `go run ./cmd/server`).
// Empty means "no file, use built-in defaults".
func resolveConfigPath() string {
	if path := os.Getenv("APPSETTINGS"); path != "" {
		return path
	}
	for _, candidate := range []string{
		"appsettings.json",
		filepath.Join("..", "..", "appsettings.json"),
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

func readConfigFile(path string) (configFile, error) {
	var fc configFile
	raw, err := os.ReadFile(path)
	if err != nil {
		return fc, err
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return fc, err
	}
	return fc, nil
}

func (fc configFile) apply(cfg *Config) {
	if fc.Port != nil {
		cfg.Port = *fc.Port
	}
	if fc.DatabaseURL != nil {
		cfg.DatabaseURL = *fc.DatabaseURL
	}
	if fc.RoundTTL != nil {
		cfg.RoundTTL = parseDuration(*fc.RoundTTL, cfg.RoundTTL, "roundTtl")
	}
	if fc.WebDir != nil {
		cfg.WebDir = *fc.WebDir
	}
	if fc.MigrationsDir != nil {
		cfg.MigrationsDir = *fc.MigrationsDir
	}
	if fc.CleanupInterval != nil {
		cfg.CleanupInterval = parseDuration(*fc.CleanupInterval, cfg.CleanupInterval, "cleanupInterval")
	}
	if fc.HTTPReadTimeout != nil {
		cfg.ReadTimeout = parseDuration(*fc.HTTPReadTimeout, cfg.ReadTimeout, "httpReadTimeout")
	}
	if fc.HTTPWriteTimeout != nil {
		cfg.WriteTimeout = parseDuration(*fc.HTTPWriteTimeout, cfg.WriteTimeout, "httpWriteTimeout")
	}
	if fc.Env != nil {
		cfg.Env = *fc.Env
	}
	if fc.SessionTTL != nil {
		cfg.SessionTTL = parseDuration(*fc.SessionTTL, cfg.SessionTTL, "sessionTtl")
	}
	if fc.SessionSliding != nil {
		cfg.SessionSliding = parseDuration(*fc.SessionSliding, cfg.SessionSliding, "sessionSliding")
	}
	if fc.SessionAbsolute != nil {
		cfg.SessionAbsolute = parseDuration(*fc.SessionAbsolute, cfg.SessionAbsolute, "sessionAbsolute")
	}
	if fc.Limits != nil {
		fc.Limits.apply(&cfg.Limits)
	}
}

func (fl limitsFile) apply(lim *domain.Limits) {
	if fl.MinLength != nil {
		lim.MinLength = *fl.MinLength
	}
	if fl.MaxLength != nil {
		lim.MaxLength = *fl.MaxLength
	}
	if fl.MinMemorizeSec != nil {
		lim.MinMemorizeSec = *fl.MinMemorizeSec
	}
	if fl.MaxMemorizeSec != nil {
		lim.MaxMemorizeSec = *fl.MaxMemorizeSec
	}
	if fl.DefaultType != nil {
		lim.DefaultType = domain.Type(*fl.DefaultType)
	}
	if fl.DefaultLength != nil {
		lim.DefaultLength = *fl.DefaultLength
	}
	if fl.DefaultMemorizeSec != nil {
		lim.DefaultMemorizeSec = *fl.DefaultMemorizeSec
	}
	if fl.NumbersDomain != nil {
		lim.NumbersDomain = *fl.NumbersDomain
	}
	if fl.Palette != nil {
		lim.Palette = fl.Palette
	}
	if fl.CardRanks != nil {
		lim.CardRanks = fl.CardRanks
	}
	if fl.CardSuits != nil {
		lim.CardSuits = fl.CardSuits
	}
}

// parseDuration parses raw or warns on stderr and keeps the fallback.
func parseDuration(raw string, fallback time.Duration, key string) time.Duration {
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: config key %q: bad duration %q, keeping %v\n", key, raw, fallback)
		return fallback
	}
	return value
}

// applyEnv overlays environment variables on top of the file.
// A var that is unset or blank keeps the file value.
func applyEnv(cfg *Config) {
	lim := &cfg.Limits
	cfg.Port = env("PORT", cfg.Port)
	if raw, ok := os.LookupEnv("DATABASE_URL"); ok {
		// Explicitly empty DATABASE_URL fails fast in cmd/server,
		// even if appsettings.json sets one.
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
		lim.DefaultType = domain.Type(value)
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

// AuthProviders returns enabled provider names for GET /api/config.
func (c Config) AuthProviders() []string {
	var out []string
	if c.GoogleClientID != "" && c.GoogleClientSecret != "" {
		out = append(out, "google")
	}
	if c.GitHubClientID != "" && c.GitHubClientSecret != "" {
		out = append(out, "github")
	}
	return out
}

// lookup returns the trimmed value and whether it is set and non-blank.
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

// envList parses "a,b,c" (spaces tolerated). Unset/blank keeps the fallback.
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

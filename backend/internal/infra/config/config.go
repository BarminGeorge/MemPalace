package config

import (
	"fmt"
	"time"

	"mempalace/internal/domain/game"
)

type Config struct {
	Port          string
	MetricsPort   string
	DatabaseURL   string
	RoundTTL      time.Duration
	WebDir        string
	MigrationsDir string

	CleanupInterval time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration

	ShutdownTimeout time.Duration
	JanitorEnabled  bool

	Limits game.Limits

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

	OTLPEndpoint string
	OTLPInsecure bool
	OTELDisabled bool

	Source string
}

func Load() Config {
	cfg, _ := LoadWithWarnings()
	return cfg
}

func LoadWithWarnings() (Config, []string) {
	var warnings []string
	cfg := Config{
		Port:            "8080",
		MetricsPort:     "9090",
		RoundTTL:        time.Hour,
		WebDir:          "web",
		MigrationsDir:   "migrations",
		CleanupInterval: 5 * time.Minute,
		ReadTimeout:     10 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		JanitorEnabled:  true,
		Limits:          game.DefaultLimits(),
		Source:          "(built-in defaults)",
		SessionTTL:      7 * 24 * time.Hour,
		SessionSliding:  24 * time.Hour,
		SessionAbsolute: 30 * 24 * time.Hour,
		Env:             "prod",
	}
	if path := resolveConfigPath(); path != "" {
		fc, err := readConfigFile(path)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("config %q ignored: %v", path, err))
		} else {
			warnings = append(warnings, fc.apply(&cfg)...)
			cfg.Source = path
		}
	}
	applyEnv(&cfg)
	cfg.Limits = cfg.Limits.Sanitized()
	return cfg, warnings
}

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

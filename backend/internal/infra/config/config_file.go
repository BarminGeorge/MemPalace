package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mempalace/internal/domain/game"
)

type configFile struct {
	Port             *string     `json:"port"`
	MetricsPort      *string     `json:"metricsPort"`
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
	MinLength          *int    `json:"minLength"`
	MaxLength          *int    `json:"maxLength"`
	MinMemorizeSec     *int    `json:"minMemorizeSec"`
	MaxMemorizeSec     *int    `json:"maxMemorizeSec"`
	DefaultType        *string `json:"defaultType"`
	DefaultLength      *int    `json:"defaultLength"`
	DefaultMemorizeSec *int    `json:"defaultMemorizeSec"`
	NumbersDomain      *int    `json:"numbersDomain"`
}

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
	raw, err := os.ReadFile(path) //nolint:gosec // config path is operator-controlled
	if err != nil {
		return fc, err
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return fc, err
	}
	return fc, nil
}

func (fc configFile) apply(cfg *Config) []string {
	var warnings []string
	keep := func(raw *string, dst *time.Duration, key string) {
		if raw == nil {
			return
		}
		value, warning := parseDuration(*raw, *dst, key)
		*dst = value
		if warning != "" {
			warnings = append(warnings, warning)
		}
	}
	set(&cfg.Port, fc.Port)
	set(&cfg.MetricsPort, fc.MetricsPort)
	set(&cfg.DatabaseURL, fc.DatabaseURL)
	keep(fc.RoundTTL, &cfg.RoundTTL, "roundTtl")
	set(&cfg.WebDir, fc.WebDir)
	set(&cfg.MigrationsDir, fc.MigrationsDir)
	keep(fc.CleanupInterval, &cfg.CleanupInterval, "cleanupInterval")
	keep(fc.HTTPReadTimeout, &cfg.ReadTimeout, "httpReadTimeout")
	keep(fc.HTTPWriteTimeout, &cfg.WriteTimeout, "httpWriteTimeout")
	set(&cfg.Env, fc.Env)
	keep(fc.SessionTTL, &cfg.SessionTTL, "sessionTtl")
	keep(fc.SessionSliding, &cfg.SessionSliding, "sessionSliding")
	keep(fc.SessionAbsolute, &cfg.SessionAbsolute, "sessionAbsolute")
	if fc.Limits != nil {
		fc.Limits.apply(&cfg.Limits)
	}
	return warnings
}

func (fl limitsFile) apply(lim *game.Limits) {
	set(&lim.MinLength, fl.MinLength)
	set(&lim.MaxLength, fl.MaxLength)
	set(&lim.MinMemorizeSec, fl.MinMemorizeSec)
	set(&lim.MaxMemorizeSec, fl.MaxMemorizeSec)
	if fl.DefaultType != nil {
		lim.DefaultType = game.Type(*fl.DefaultType)
	}
	set(&lim.DefaultLength, fl.DefaultLength)
	set(&lim.DefaultMemorizeSec, fl.DefaultMemorizeSec)
	set(&lim.NumbersDomain, fl.NumbersDomain)
}

func set[T any](dst *T, src *T) {
	if src != nil {
		*dst = *src
	}
}

func parseDuration(raw string, fallback time.Duration, key string) (time.Duration, string) {
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fallback, fmt.Sprintf("config key %q: bad duration %q, keeping %v", key, raw, fallback)
	}
	return value, ""
}

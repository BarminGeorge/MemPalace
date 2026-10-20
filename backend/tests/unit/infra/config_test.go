package infra_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"mempalace/internal/infra/config"
)

// isolate detaches the test from any real appsettings.json on disk.
func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("APPSETTINGS", filepath.Join(t.TempDir(), "missing.json"))
}

func TestLoadDefaults(t *testing.T) {
	isolate(t)
	cfg := config.Load()
	if cfg.Port != "8080" {
		t.Errorf("default port: want 8080 got %q", cfg.Port)
	}
	if cfg.RoundTTL != time.Hour {
		t.Errorf("default ttl: want 1h got %v", cfg.RoundTTL)
	}
	if cfg.CleanupInterval != 5*time.Minute {
		t.Errorf("default cleanup: want 5m got %v", cfg.CleanupInterval)
	}
	if cfg.ReadTimeout != 10*time.Second || cfg.WriteTimeout != 10*time.Second {
		t.Errorf("default timeouts: want 10s/10s got %v/%v", cfg.ReadTimeout, cfg.WriteTimeout)
	}
	lim := cfg.Limits
	if lim.MinLength != 3 || lim.MaxLength != 15 {
		t.Errorf("default length range: got %d..%d", lim.MinLength, lim.MaxLength)
	}
	if len(lim.Palette) != 6 || lim.NumbersDomain != 100 {
		t.Errorf("default palette/domain: %+v", lim)
	}
	if cfg.Source != "(built-in defaults)" {
		t.Errorf("source: want built-in defaults, got %q", cfg.Source)
	}
}

func writeFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "appsettings.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadFromFile(t *testing.T) {
	path := writeFile(t, `{
		"port": "9090",
		"roundTtl": "30m",
		"cleanupInterval": "1m",
		"limits": {
			"minLength": 2,
			"maxLength": 6,
			"defaultType": "colors",
			"defaultLength": 4,
			"numbersDomain": 10,
			"palette": ["pink", "cyan"],
			"cardRanks": ["A", "K"],
			"cardSuits": ["S", "H"]
		}
	}`)
	t.Setenv("APPSETTINGS", path)

	cfg := config.Load()
	if cfg.Source != path {
		t.Errorf("source: want %q got %q", path, cfg.Source)
	}
	if cfg.Port != "9090" || cfg.RoundTTL != 30*time.Minute || cfg.CleanupInterval != time.Minute {
		t.Errorf("file ops: %+v", cfg)
	}
	lim := cfg.Limits
	if lim.MinLength != 2 || lim.MaxLength != 6 {
		t.Errorf("file range: got %d..%d", lim.MinLength, lim.MaxLength)
	}
	if string(lim.DefaultType) != "colors" || lim.DefaultLength != 4 {
		t.Errorf("file defaults: %+v", lim)
	}
	if lim.NumbersDomain != 10 || len(lim.Palette) != 2 || lim.DeckSize() != 4 {
		t.Errorf("file domain/palette/deck: %+v", lim)
	}
	// Untouched keys keep built-in defaults.
	if lim.MinMemorizeSec != 3 || lim.MaxMemorizeSec != 120 {
		t.Errorf("untouched keys must stay default: %+v", lim)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	path := writeFile(t, `{"port": "9090", "limits": {"maxLength": 6, "palette": ["pink"]}}`)
	t.Setenv("APPSETTINGS", path)
	t.Setenv("PORT", "7070")
	t.Setenv("MAX_LENGTH", "9")
	t.Setenv("DATABASE_URL", "postgres://x")

	cfg := config.Load()
	if cfg.Port != "7070" {
		t.Errorf("env must beat file for port, got %q", cfg.Port)
	}
	if cfg.Limits.MaxLength != 9 {
		t.Errorf("env must beat file for maxLength, got %d", cfg.Limits.MaxLength)
	}
	if len(cfg.Limits.Palette) != 1 || cfg.Limits.Palette[0] != "pink" {
		t.Errorf("file palette must survive without env, got %v", cfg.Limits.Palette)
	}
	if cfg.DatabaseURL != "postgres://x" {
		t.Errorf("env database url: got %q", cfg.DatabaseURL)
	}
}

func TestExplicitEmptyDatabaseURLClearsFile(t *testing.T) {
	path := writeFile(t, `{"databaseUrl": "postgres://file"}`)
	t.Setenv("APPSETTINGS", path)
	t.Setenv("DATABASE_URL", "")

	cfg := config.Load()
	if cfg.DatabaseURL != "" {
		t.Errorf("explicit empty DATABASE_URL must clear file value, got %q", cfg.DatabaseURL)
	}
}

func TestBadFileFallsBack(t *testing.T) {
	t.Setenv("APPSETTINGS", writeFile(t, `{"port": `))
	cfg := config.Load()
	if cfg.Port != "8080" || cfg.Limits.MaxLength != 15 {
		t.Errorf("malformed file must fall back to defaults: %+v", cfg)
	}
}

func TestLoadFromEnv(t *testing.T) {
	isolate(t)
	t.Setenv("MIN_LENGTH", "2")
	t.Setenv("MAX_LENGTH", "6")
	t.Setenv("MIN_MEMORIZE_SEC", "5")
	t.Setenv("MAX_MEMORIZE_SEC", "60")
	t.Setenv("DEFAULT_TYPE", "colors")
	t.Setenv("DEFAULT_LENGTH", "4")
	t.Setenv("DEFAULT_MEMORIZE_SEC", "20")
	t.Setenv("NUMBERS_DOMAIN", "10")
	t.Setenv("PALETTE", "pink, cyan")
	t.Setenv("CARD_RANKS", "A,K")
	t.Setenv("CARD_SUITS", "S,H")
	t.Setenv("CLEANUP_INTERVAL", "1m")
	t.Setenv("HTTP_READ_TIMEOUT", "5s")
	t.Setenv("MIGRATIONS_DIR", "db/migrations")

	cfg := config.Load()
	lim := cfg.Limits
	if lim.MinLength != 2 || lim.MaxLength != 6 {
		t.Errorf("length range: got %d..%d", lim.MinLength, lim.MaxLength)
	}
	if lim.MinMemorizeSec != 5 || lim.MaxMemorizeSec != 60 {
		t.Errorf("memorize range: got %d..%d", lim.MinMemorizeSec, lim.MaxMemorizeSec)
	}
	if string(lim.DefaultType) != "colors" || lim.DefaultLength != 4 || lim.DefaultMemorizeSec != 20 {
		t.Errorf("defaults: %+v", lim)
	}
	if lim.NumbersDomain != 10 {
		t.Errorf("domain: got %d", lim.NumbersDomain)
	}
	if len(lim.Palette) != 2 || lim.Palette[0] != "pink" || lim.Palette[1] != "cyan" {
		t.Errorf("palette: got %v", lim.Palette)
	}
	if len(lim.CardRanks) != 2 || len(lim.CardSuits) != 2 {
		t.Errorf("deck: got %v x %v", lim.CardRanks, lim.CardSuits)
	}
	if cfg.CleanupInterval != time.Minute || cfg.ReadTimeout != 5*time.Second {
		t.Errorf("ops: got %v/%v", cfg.CleanupInterval, cfg.ReadTimeout)
	}
	if cfg.MigrationsDir != "db/migrations" {
		t.Errorf("migrations dir: got %q", cfg.MigrationsDir)
	}
}

func TestLoadBadEnvFallsBack(t *testing.T) {
	isolate(t)
	t.Setenv("MIN_LENGTH", "not-a-number")
	t.Setenv("MAX_LENGTH", "2") // below sanitized min -> defaults
	t.Setenv("PALETTE", "   ")
	t.Setenv("ROUND_TTL", "bogus")
	t.Setenv("DEFAULT_TYPE", "pairs")

	cfg := config.Load()
	if cfg.Limits.MinLength != 3 || cfg.Limits.MaxLength != 15 {
		t.Errorf("bad ranges must fall back to 3..15, got %d..%d",
			cfg.Limits.MinLength, cfg.Limits.MaxLength)
	}
	if len(cfg.Limits.Palette) != 6 {
		t.Errorf("blank palette must fall back, got %v", cfg.Limits.Palette)
	}
	if cfg.RoundTTL != time.Hour {
		t.Errorf("bad ttl must fall back to 1h, got %v", cfg.RoundTTL)
	}
	if string(cfg.Limits.DefaultType) != "numbers" {
		t.Errorf("bad default type must fall back, got %q", cfg.Limits.DefaultType)
	}
}

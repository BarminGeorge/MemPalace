package config

import (
	"strconv"
	"testing"
	"time"
)

func TestEnvValueParsesTypedValues(t *testing.T) {
	t.Setenv("MP_ENV_VALUE_INT", "42")
	if got := envValue("MP_ENV_VALUE_INT", 7, strconv.Atoi); got != 42 {
		t.Errorf("int: want 42 got %d", got)
	}

	t.Setenv("MP_ENV_VALUE_BOOL", "true")
	if got := envValue("MP_ENV_VALUE_BOOL", false, strconv.ParseBool); !got {
		t.Errorf("bool: want true got false")
	}

	t.Setenv("MP_ENV_VALUE_DURATION", "90s")
	if got := envValue("MP_ENV_VALUE_DURATION", time.Minute, time.ParseDuration); got != 90*time.Second {
		t.Errorf("duration: want 90s got %v", got)
	}
}

func TestEnvValueTrimsAndFallsBack(t *testing.T) {
	t.Setenv("MP_ENV_VALUE_SPACES", "  42  ")
	if got := envValue("MP_ENV_VALUE_SPACES", 7, strconv.Atoi); got != 42 {
		t.Errorf("spaces: want 42 got %d", got)
	}

	t.Setenv("MP_ENV_VALUE_EMPTY", "")
	if got := envValue("MP_ENV_VALUE_EMPTY", 7, strconv.Atoi); got != 7 {
		t.Errorf("empty: want fallback 7 got %d", got)
	}

	t.Setenv("MP_ENV_VALUE_INVALID", "not-a-number")
	if got := envValue("MP_ENV_VALUE_INVALID", 7, strconv.Atoi); got != 7 {
		t.Errorf("invalid: want fallback 7 got %d", got)
	}
}

func TestSetOverlaysOnlyNonNilValues(t *testing.T) {
	port := "8080"
	set(&port, nil)
	if port != "8080" {
		t.Errorf("nil source must keep destination, got %q", port)
	}

	next := "9090"
	set(&port, &next)
	if port != "9090" {
		t.Errorf("non-nil source must overwrite, got %q", port)
	}
}

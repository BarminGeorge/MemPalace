package main

import (
	"testing"

	"mempalace/internal/infra"
)

// 12-factor Ф4/Ф6/Ф10: процесс stateless, состояние только в PG.
// Пустой DATABASE_URL — fail fast с понятной ошибкой (memory store
// остался только test-адаптером в tests/, cmd/server его не выбирает).
func TestValidateRuntimeRequiresDatabaseURL(t *testing.T) {
	cfg := infra.Config{DatabaseURL: ""}
	if err := validateRuntime(cfg); err == nil {
		t.Fatal("empty DATABASE_URL must not start the server")
	}
	cfg.DatabaseURL = "postgres://mempalace:mempalace@localhost:5432/mempalace?sslmode=disable"
	if err := validateRuntime(cfg); err != nil {
		t.Fatalf("set DATABASE_URL must start, got %v", err)
	}
}

// 12-factor Ф12: миграции — one-off процесс тем же образом:
// `server migrate`, дефолт — serve без DDL.
func TestSubcommandDefaultsToServe(t *testing.T) {
	if got := subcommand([]string{"server"}); got != "serve" {
		t.Errorf("no args: want serve got %q", got)
	}
	if got := subcommand([]string{"server", "migrate"}); got != "migrate" {
		t.Errorf("migrate arg: want migrate got %q", got)
	}
	if got := subcommand([]string{"server", "bogus"}); got != "usage" {
		t.Errorf("unknown arg: want usage got %q", got)
	}
}

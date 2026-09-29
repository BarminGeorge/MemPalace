package main

import (
	"testing"

	"mempalace/internal/infra"
)

// 12-factor F4/F6/F10: stateless process, state only in PG.
// Empty DATABASE_URL fails fast with a clear error (memory store
// is a test-only adapter in tests/, cmd/server never selects it).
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

// 12-factor F12: migrations are a one-off process with the same image:
// `server migrate`, default is serve without DDL.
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

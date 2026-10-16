// Server is the composition-root binary. It only builds a signal-aware
// context and hands control to internal/app, which owns config loading,
// command dispatch (serve|migrate), and the HTTP lifecycle. All state lives
// in PostgreSQL; the process itself is stateless (12-factor F4/F6/F10).
//
// The version string is baked in at build time via ldflags ("dev" outside
// Docker) and passed through so the API can report it.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"mempalace/internal/app"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, os.Args[1:], version); err != nil {
		os.Exit(1)
	}
}

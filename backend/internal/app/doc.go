// Package app is the composition root: it loads configuration, dispatches
// the serve and migrate commands, and wires infra adapters, services, and
// the HTTP router into the running server.
//
// It is the only place that knows the concrete adapter set; api, service,
// and domain stay unaware of each other's construction. The process is
// stateless (12-factor F4/F6/F10): serve never runs DDL, migrate is a
// one-off process with the same image and env, and the >=32-byte
// SESSION_SECRET is checked only in serve. A missing DATABASE_URL aborts
// startup. Migrations run with a 30s statement timeout, trying the working
// directory first and the repo layout second. On SIGINT/SIGTERM in-flight
// requests drain within ShutdownTimeout and the same context stops the
// janitor.
package app

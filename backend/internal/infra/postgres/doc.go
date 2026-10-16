// Package postgres implements the service stores on PostgreSQL via pgx:
// rounds, users, and opaque sessions. Missing, expired, and checked rows
// surface as service.ErrNotFound, never as driver errors.
//
// RoundRepo.Get hides missing, expired, and checked rounds behind
// ErrNotFound, and MarkChecked succeeds exactly once. UserRepo.Upsert
// matches on (provider, provider_sub) and refreshes the profile fields.
// SessionRepo stores only the token hash and purges sessions past either
// deadline.
package postgres

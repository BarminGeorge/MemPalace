// Package postgres implements the service stores on PostgreSQL via pgx:
// rounds, users, and opaque sessions. A missing row surfaces as
// service.ErrNotFound; every other driver or connection failure is wrapped
// and returned so it reaches the 500 path instead of becoming a fake miss.
// MapStoreError translates the two exceptions: malformed UUID text (22P02)
// is an absent id (ErrNotFound), and a CHECK violation (23514) becomes a
// generic 400 while the constraint name stays in the log. Connect failures
// wrap service.ErrUnavailable (HTTP 503).
//
// RoundRepo.Get returns the stored round as-is because expiry and
// single-use policy belong to the rounds service, not to SQL. MarkChecked
// stamps checked_at once and reports ErrNotFound when no row matched.
// UserRepo.Upsert is one INSERT ... ON CONFLICT (provider, provider_sub)
// ... RETURNING statement, so concurrent first logins update instead of
// failing. SessionRepo stores only the token hash and purges sessions past
// either deadline; logout delete errors are propagated, not swallowed.
package postgres

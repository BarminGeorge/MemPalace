// Package auth implements login sessions: OAuth profile validation, user
// upsert, session creation with sliding renewal, lookup, and logout. Storage
// arrives through the UserStore and SessionStore ports; OAuth code exchange
// lives in infra.
//
// Only verified provider profiles reach Login; Google logins additionally
// require a verified email. Me resolves sha256(raw), renews the session on a
// sliding window capped by the absolute deadline, deletes expired sessions,
// and reports them as unauthorized. Logout is idempotent.
package auth

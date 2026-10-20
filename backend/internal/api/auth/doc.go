// Package auth owns the OAuth login edge: login redirect, callback, current
// user, and logout. It validates state and the pending PKCE handoff, sets the
// session cookie, and maps any failure to the login page or a JSON error.
// The per-IP login/callback limiter is in-memory per engine (30/min), so
// replicas do not share budgets.
package auth

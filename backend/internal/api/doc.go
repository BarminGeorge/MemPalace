// Package api is the HTTP edge of MemPalace: route map, JSON DTO binding,
// and error-to-status mapping. Auth routes are public; rounds require a
// session. It owns no business logic and never touches storage directly.
//
// Requests each emit one JSON log line (2xx info, 4xx warn, 5xx error),
// carrying the acting user when a session is present; sequences, tokens,
// and OAuth codes are never logged, and /healthz and /api/version stay
// silent. Panics become a JSON error line and a 500. writeServiceErr maps
// ErrNotFound to 404, ErrUnauthorized/ErrAuthFailed to 401, and ErrValidation
// to 400 with the detail; storage internals stay behind generic 500s. Bodies
// are decoded strictly (unknown fields rejected), and round ranges are
// validated manually because they come from runtime config.
//
// Static serving is a whitelisted asset set with path traversal and
// directory reads rejected; HTML is sent Cache-Control: no-store so the
// Back button cannot replay a memorization sequence. Cookies: mp_session
// carries the session token, mp_oauth_state binds one OAuth flow to the
// browser (10 min); both are HttpOnly, SameSite=Lax, and Secure unless env
// is dev. The login/callback rate limiter is in-memory per engine (30/min),
// so replicas do not share budgets. Behind the proxy, only loopback and
// RFC1918 peers are trusted, so a spoofed X-Forwarded-For is ignored.
// Providers may be nil in tests without OAuth.
package api

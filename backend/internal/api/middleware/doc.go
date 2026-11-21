// Package middleware holds the gin middleware stack: Prometheus request
// metrics, one JSON log line per request (2xx info, 4xx warn, 5xx error), and
// panic recovery (JSON 500 plus the stack in the error log). A service
// Reason hidden behind a coarse 404 is logged as the reason field. Sequences,
// tokens, and OAuth codes are never logged, and /healthz, /livez, /readyz,
// and /api/version stay silent.
package middleware

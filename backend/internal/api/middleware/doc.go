// Package middleware holds the gin middleware stack: Prometheus request
// metrics, one JSON log line per request (2xx info, 4xx warn, 5xx error), and
// panic recovery. Sequences, tokens, and OAuth codes are never logged, and
// /healthz and /api/version stay silent.
package middleware

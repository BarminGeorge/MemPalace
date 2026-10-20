// Package httpx holds the shared HTTP response mapping: JSON bodies and the
// service-error-to-status translation. ErrNotFound maps to 404,
// ErrUnauthorized/ErrAuthFailed to 401, ErrValidation to 400 with the detail,
// ErrUnavailable to 503, and storage internals stay behind generic 500s that
// are logged with their cause. Reasons hidden behind a coarse 404
// (missing/expired/checked/foreign) are stored under ErrorReasonKey so the
// request logger can record them without changing the public body.
package httpx

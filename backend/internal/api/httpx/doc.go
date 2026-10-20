// Package httpx holds the shared HTTP response mapping: JSON bodies and the
// service-error-to-status translation. ErrNotFound maps to 404,
// ErrUnauthorized/ErrAuthFailed to 401, ErrValidation to 400 with the detail,
// and storage internals stay behind generic 500s.
package httpx

// Package httpx holds the shared HTTP response mapping: JSON bodies and the
// service-error-to-status translation. Unavailable maps to 404,
// ErrUnauthorized/ErrAuthFailed to 401, ErrValidation to 400 with the detail,
// ErrUnavailable to 503, and a raw ErrNotFound or storage internal stays a
// generic 500 that is logged with its cause. Reasons hidden behind a coarse
// 404 (missing/expired/checked/foreign) are stored under ErrorReasonKey so the
// request logger can record them without changing the public body.
package httpx

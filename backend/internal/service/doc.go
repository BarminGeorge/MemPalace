// Package service is the application layer of MemPalace. It is split into
// rounds (create/check use-cases) and auth (login, session lookup, logout).
// Both depend on domain plus the standard library only; storage arrives
// through ports, never as SQL, HTTP codes, or HTML. Shared sentinel errors
// and the IDGen port live here so both modules can use them.
//
// Sentinels mean business outcomes only: stores return ErrNotFound for an
// absent row and the raw wrapped error for anything else. Use Invalid to
// reject input; it matches ErrValidation via errors.Is and exposes the
// reason through Detail. Use Unavailable when a resource exists but the
// caller cannot use it; it matches ErrNotFound and exposes a Reason such as
// missing, expired, checked, or foreign. ErrAuthFailed and ErrUnauthorized
// stay distinct at the edge (same status, different public message).
// ErrUnavailable marks a dependency outage (HTTP 503). Adapters translate
// driver-specific failures with postgres.MapStoreError; anything left
// untouched is logged and answered as 500.
package service

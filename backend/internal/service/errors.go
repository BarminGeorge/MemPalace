package service

import "errors"

// Sentinels describe outcomes, never presentation text. Stores report an
// absent row as ErrNotFound; the API layer owns the user-facing wording.
var (
	// ErrNotFound means a storage row is absent. Services translate it into
	// a domain-specific outcome before it reaches the API.
	ErrNotFound = errors.New("not found")
	// ErrUnavailable means a dependency (database, provider) is down. It must
	// never be confused with UnavailableError (a business rejection).
	ErrUnavailable  = errors.New("dependency unavailable")
	ErrValidation   = errors.New("validation error")
	ErrUnauthorized = errors.New("unauthorized")
	ErrAuthFailed   = errors.New("authentication failed")
)

type UnavailableReason string

const (
	ReasonMissing UnavailableReason = "missing"
	ReasonExpired UnavailableReason = "expired"
	ReasonChecked UnavailableReason = "checked"
	ReasonForeign UnavailableReason = "foreign"
)

type UnavailableError struct{ reason UnavailableReason }

func (e *UnavailableError) Error() string {
	return "round unavailable: " + string(e.reason)
}

func (e *UnavailableError) Unwrap() []error { return []error{ErrNotFound} }

func (e *UnavailableError) Reason() UnavailableReason { return e.reason }

func Unavailable(reason UnavailableReason) error { return &UnavailableError{reason: reason} }

type ValidationError struct{ detail error }

func (e *ValidationError) Error() string {
	return ErrValidation.Error() + ": " + e.detail.Error()
}

func (e *ValidationError) Unwrap() []error {
	return []error{ErrValidation, e.detail}
}

func (e *ValidationError) Detail() error { return e.detail }

func Invalid(detail error) error { return &ValidationError{detail: detail} }

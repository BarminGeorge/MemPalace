package oauth

import (
	"context"
	"errors"
	"fmt"
	"net"

	"golang.org/x/oauth2"

	"mempalace/internal/service"
)

// tokenExchangeError separates "the provider rejected this login" from "we
// could not reach the provider". Only the first is a user-facing auth failure;
// the second must be logged as an infrastructure error and answered with 503.
func tokenExchangeError(provider string, err error) error {
	var retrieve *oauth2.RetrieveError
	if errors.As(err, &retrieve) {
		if retrieve.Response != nil && retrieve.Response.StatusCode >= 500 {
			return fmt.Errorf("%w: %s token exchange: %w", service.ErrUnavailable, provider, err)
		}
		return service.ErrAuthFailed
	}
	return fmt.Errorf("%w: %s token exchange: %w", service.ErrUnavailable, provider, err)
}

type statusError struct {
	op     string
	status int
}

func (e *statusError) Error() string { return fmt.Sprintf("github %s: %d", e.op, e.status) }

// providerRequestError classifies a failed provider API call. Network/5xx/429
// failures are outages; other 4xx responses mean the token/profile is unusable.
func providerRequestError(op string, err error) error {
	if errors.Is(err, service.ErrAuthFailed) {
		return err
	}
	var statusErr *statusError
	if errors.As(err, &statusErr) {
		if statusErr.status >= 500 || statusErr.status == 429 {
			return fmt.Errorf("%w: %w", service.ErrUnavailable, err)
		}
		return service.ErrAuthFailed
	}
	return fmt.Errorf("%w: %w", service.ErrUnavailable, err)
}

// googleVerifyError separates a transient key-fetch/network failure from a
// token the user actually failed to present.
func googleVerifyError(err error) error {
	var netErr net.Error
	if errors.As(err, &netErr) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("%w: google id token verify: %w", service.ErrUnavailable, err)
	}
	return service.ErrAuthFailed
}

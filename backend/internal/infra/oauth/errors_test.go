package oauth

import (
	"errors"
	"net/http"
	"net/url"
	"testing"

	"golang.org/x/oauth2"

	"mempalace/internal/service"
)

func TestTokenExchangeErrorClassifies(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "provider 4xx is a rejected login",
			err:  &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusBadRequest}},
			want: service.ErrAuthFailed,
		},
		{
			name: "provider 5xx is an outage",
			err:  &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusBadGateway}},
			want: service.ErrUnavailable,
		},
		{
			name: "network failure is an outage",
			err:  errors.New("dial tcp: connection refused"),
			want: service.ErrUnavailable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tokenExchangeError("google", tt.err)
			if !errors.Is(got, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, got)
			}
		})
	}
}

func TestProviderRequestErrorKeepsUserRejection(t *testing.T) {
	got := providerRequestError("emails", service.ErrAuthFailed)
	if !errors.Is(got, service.ErrAuthFailed) {
		t.Fatalf("want ErrAuthFailed, got %v", got)
	}
	if errors.Is(got, service.ErrUnavailable) {
		t.Errorf("user rejection must not be classified as an outage: %v", got)
	}
}

func TestGoogleVerifyErrorClassifies(t *testing.T) {
	outage := &url.Error{Op: "Get", URL: "https://accounts.google.com/keys", Err: errors.New("connection refused")}
	if got := googleVerifyError(outage); !errors.Is(got, service.ErrUnavailable) {
		t.Errorf("network failure: want ErrUnavailable, got %v", got)
	}
	if got := googleVerifyError(errors.New("oidc: signature invalid")); !errors.Is(got, service.ErrAuthFailed) {
		t.Errorf("bad token: want ErrAuthFailed, got %v", got)
	}
}

func TestSelectPrimaryEmailRejectsUnverified(t *testing.T) {
	if _, err := selectPrimaryEmail([]ghEmail{{Email: "a@x.com", Primary: true, Verified: false}}); !errors.Is(err, service.ErrAuthFailed) {
		t.Fatalf("want ErrAuthFailed, got %v", err)
	}
}

func TestSelectPrimaryEmailReturnsVerified(t *testing.T) {
	email, err := selectPrimaryEmail([]ghEmail{{Email: "a@x.com", Primary: true, Verified: true}})
	if err != nil || email != "a@x.com" {
		t.Fatalf("want a@x.com, got %q, %v", email, err)
	}
}

func TestProviderRequestErrorClassifies(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "401", err: &statusError{op: "user", status: http.StatusUnauthorized}, want: service.ErrAuthFailed},
		{name: "429", err: &statusError{op: "user", status: http.StatusTooManyRequests}, want: service.ErrUnavailable},
		{name: "500", err: &statusError{op: "user", status: http.StatusInternalServerError}, want: service.ErrUnavailable},
		{name: "network", err: errors.New("timeout"), want: service.ErrUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := providerRequestError("user", tt.err)
			if !errors.Is(got, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, got)
			}
		})
	}
}

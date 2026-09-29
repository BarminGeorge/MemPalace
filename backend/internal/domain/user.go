package domain

import (
	"fmt"
	"strings"
	"time"
)

// Provider is an OAuth identity source. Only google (OIDC) and github
// (OAuth2-only) exist; no passwords by design.
type Provider string

// Supported identity providers.
const (
	ProviderGoogle Provider = "google"
	ProviderGitHub Provider = "github"
)

// supportedProviders is the canonical list in stable API order; Validate
// and error text both derive from it so they can never disagree.
var supportedProviders = []Provider{ProviderGoogle, ProviderGitHub}

// providerNames joins supported providers for errors: "google|github".
func providerNames() string {
	names := make([]string, len(supportedProviders))
	for i, p := range supportedProviders {
		names[i] = string(p)
	}
	return strings.Join(names, "|")
}

// Validate reports whether p is a supported provider.
func (p Provider) Validate() error {
	for _, supported := range supportedProviders {
		if p == supported {
			return nil
		}
	}
	return fmt.Errorf("provider must be %s", providerNames())
}

// User is one row in `users`. Identity key is (Provider, ProviderSub);
// email is informational only and never used for cross-provider linking
// (anti-takeover).
type User struct {
	ID          string
	Provider    Provider
	ProviderSub string
	Email       string
	Name        string
	AvatarURL   string
	CreatedAt   time.Time
	LastLoginAt time.Time
}

// Valid reports whether u carries the minimum fields for login.
func (u User) Valid() bool {
	return u.ID != "" && u.ProviderSub != "" && u.Email != "" && u.Provider.Validate() == nil
}

// Session is one row in `sessions`. Only HashToken (sha256 hex) is stored;
// the raw token lives only in the HttpOnly cookie.
type Session struct {
	TokenHash         string
	UserID            string
	CreatedAt         time.Time
	ExpiresAt         time.Time
	AbsoluteExpiresAt time.Time
}

// Expired reports whether s is past its sliding or absolute deadline.
func (s Session) Expired(now time.Time) bool {
	return !now.Before(s.ExpiresAt) || !now.Before(s.AbsoluteExpiresAt)
}

package domain

import (
	"errors"
	"time"
)

// Provider is an OAuth identity source. Only google (OIDC) and github
// (OAuth2-only) exist in mempalace-auth; no passwords by design (Q3).
type Provider string

const (
	ProviderGoogle Provider = "google"
	ProviderGitHub Provider = "github"
)

func (p Provider) Validate() error {
	switch p {
	case ProviderGoogle, ProviderGitHub:
		return nil
	default:
		return errors.New("provider must be google|github")
	}
}

// User is one row in `users`. Identity key is (Provider, ProviderSub);
// email is informational only and never used for cross-provider linking
// (anti-takeover, Q9).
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

func (s Session) Expired(now time.Time) bool {
	return !now.Before(s.ExpiresAt) || !now.Before(s.AbsoluteExpiresAt)
}

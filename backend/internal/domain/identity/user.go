package identity

import (
	"fmt"
	"strings"
	"time"
)

type Provider string

const (
	ProviderGoogle Provider = "google"
	ProviderGitHub Provider = "github"
)

var supportedProviders = []Provider{ProviderGoogle, ProviderGitHub}

func providerNames() string {
	names := make([]string, len(supportedProviders))
	for i, p := range supportedProviders {
		names[i] = string(p)
	}
	return strings.Join(names, "|")
}

func (p Provider) Validate() error {
	for _, supported := range supportedProviders {
		if p == supported {
			return nil
		}
	}
	return fmt.Errorf("provider must be %s", providerNames())
}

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

package service

import (
	"time"

	"mempalace/internal/domain"
)

type RoundStore interface {
	Save(round domain.Round) error
	Get(id string) (domain.Round, error)
	MarkChecked(id string) error
}

type IDGen interface {
	NewID() string
}

// UserStore persists users. Upsert matches on (provider, provider_sub).
type UserStore interface {
	Upsert(user domain.User) (domain.User, error)
	GetByID(id string) (domain.User, error)
}

// SessionStore persists opaque sessions keyed by sha256(raw) hex.
// SessionStore persists opaque sessions keyed by sha256(raw) hex.
// Method names avoid collision with RoundStore (same struct may implement both).
type SessionStore interface {
	CreateSession(sess domain.Session) error
	TouchSession(tokenHash string, expiresAt time.Time) error
	GetSession(tokenHash string) (domain.Session, error)
	DeleteSession(tokenHash string) error
	DeleteExpiredSessions(now time.Time) error
}

// OAuthProfile is the normalized identity a provider returns.
type OAuthProfile struct {
	Provider    domain.Provider
	ProviderSub string
	Email       string
	EmailVerify bool
	Name        string
	AvatarURL   string
}

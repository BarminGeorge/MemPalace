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

type UserStore interface {
	Upsert(user domain.User) (domain.User, error)
	GetByID(id string) (domain.User, error)
}

type SessionStore interface {
	CreateSession(sess domain.Session) error
	TouchSession(tokenHash string, expiresAt time.Time) error
	GetSession(tokenHash string) (domain.Session, error)
	DeleteSession(tokenHash string) error
	DeleteExpiredSessions(now time.Time) error
}

type OAuthProfile struct {
	Provider    domain.Provider
	ProviderSub string
	Email       string
	EmailVerify bool
	Name        string
	AvatarURL   string
}

package auth

import (
	"time"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

type UserStore interface {
	Upsert(user identity.User) (identity.User, error)
	GetByID(id string) (identity.User, error)
}

type SessionStore interface {
	CreateSession(sess identity.Session) error
	TouchSession(tokenHash string, expiresAt time.Time) error
	GetSession(tokenHash string) (identity.Session, error)
	DeleteSession(tokenHash string) error
	DeleteExpiredSessions(now time.Time) error
}

type OAuthProfile struct {
	Provider    identity.Provider
	ProviderSub string
	Email       string
	EmailVerify bool
	Name        string
	AvatarURL   string
}

type AuthService struct {
	users UserStore
	sess  SessionStore
	idGen service.IDGen
	now   func() time.Time
	ttl   SessionTTL
}

func New(users UserStore, sess SessionStore, idGen service.IDGen, ttl SessionTTL) *AuthService {
	return &AuthService{users: users, sess: sess, idGen: idGen, now: time.Now, ttl: ttl}
}

func (a *AuthService) Login(profile OAuthProfile) (identity.User, string, error) {
	if err := profile.Provider.Validate(); err != nil {
		return identity.User{}, "", service.ErrAuthFailed
	}
	if profile.ProviderSub == "" || profile.Email == "" {
		return identity.User{}, "", service.ErrAuthFailed
	}
	if profile.Provider == identity.ProviderGoogle && !profile.EmailVerify {
		return identity.User{}, "", service.ErrAuthFailed
	}
	now := a.now()
	user, err := a.users.Upsert(identity.User{
		ID:          a.idGen.NewID(),
		Provider:    profile.Provider,
		ProviderSub: profile.ProviderSub,
		Email:       profile.Email,
		Name:        profile.Name,
		AvatarURL:   profile.AvatarURL,
		CreatedAt:   now,
		LastLoginAt: now,
	})
	if err != nil {
		return identity.User{}, "", err
	}
	raw, err := newRawToken()
	if err != nil {
		return identity.User{}, "", err
	}
	if err := a.sess.CreateSession(identity.Session{
		TokenHash:         HashToken(raw),
		UserID:            user.ID,
		CreatedAt:         now,
		ExpiresAt:         now.Add(a.ttl.TTL),
		AbsoluteExpiresAt: now.Add(a.ttl.Absolute),
	}); err != nil {
		return identity.User{}, "", err
	}
	return user, raw, nil
}

func (a *AuthService) Me(raw string) (identity.User, error) {
	if raw == "" {
		return identity.User{}, service.ErrUnauthorized
	}
	now := a.now()
	sess, err := a.sess.GetSession(HashToken(raw))
	if err != nil {
		return identity.User{}, service.ErrUnauthorized
	}
	if sess.Expired(now) {
		_ = a.sess.DeleteSession(sess.TokenHash)
		return identity.User{}, service.ErrUnauthorized
	}
	if a.ttl.Sliding > 0 && sess.ExpiresAt.Before(now.Add(a.ttl.Sliding)) {
		next := now.Add(a.ttl.TTL)
		if next.After(sess.AbsoluteExpiresAt) {
			next = sess.AbsoluteExpiresAt
		}
		if next.After(sess.ExpiresAt) {
			_ = a.sess.TouchSession(sess.TokenHash, next)
		}
	}
	return a.users.GetByID(sess.UserID)
}

func (a *AuthService) Logout(raw string) error {
	if raw == "" {
		return nil
	}
	_ = a.sess.DeleteSession(HashToken(raw))
	return nil
}

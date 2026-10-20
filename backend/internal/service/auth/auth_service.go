package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

type UserStore interface {
	Upsert(ctx context.Context, user identity.User) (identity.User, error)
	GetByID(ctx context.Context, id string) (identity.User, error)
}

type SessionStore interface {
	CreateSession(ctx context.Context, sess identity.Session) error
	TouchSession(ctx context.Context, tokenHash string, expiresAt time.Time) error
	GetSession(ctx context.Context, tokenHash string) (identity.Session, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) error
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

func (a *AuthService) Login(ctx context.Context, profile OAuthProfile) (identity.User, string, error) {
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
	user, err := a.users.Upsert(ctx, identity.User{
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
		return identity.User{}, "", fmt.Errorf("upsert user: %w", err)
	}
	raw, err := newRawToken()
	if err != nil {
		return identity.User{}, "", err
	}
	if err := a.sess.CreateSession(ctx, identity.Session{
		TokenHash:         HashToken(raw),
		UserID:            user.ID,
		CreatedAt:         now,
		ExpiresAt:         now.Add(a.ttl.TTL),
		AbsoluteExpiresAt: now.Add(a.ttl.Absolute),
	}); err != nil {
		return identity.User{}, "", fmt.Errorf("create session: %w", err)
	}
	return user, raw, nil
}

func (a *AuthService) Me(ctx context.Context, raw string) (identity.User, error) {
	if raw == "" {
		return identity.User{}, service.ErrUnauthorized
	}
	now := a.now()
	sess, err := a.sess.GetSession(ctx, HashToken(raw))
	if errors.Is(err, service.ErrNotFound) {
		return identity.User{}, service.ErrUnauthorized
	}
	if err != nil {
		return identity.User{}, fmt.Errorf("get session: %w", err)
	}
	if sess.Expired(now) {
		if err := a.sess.DeleteSession(ctx, sess.TokenHash); err != nil {
			slog.Warn("delete expired session", "err", err)
		}
		return identity.User{}, service.ErrUnauthorized
	}
	if a.ttl.Sliding > 0 && sess.ExpiresAt.Before(now.Add(a.ttl.Sliding)) {
		next := now.Add(a.ttl.TTL)
		if next.After(sess.AbsoluteExpiresAt) {
			next = sess.AbsoluteExpiresAt
		}
		if next.After(sess.ExpiresAt) {
			if err := a.sess.TouchSession(ctx, sess.TokenHash, next); err != nil {
				slog.Warn("touch session", "err", err)
			}
		}
	}
	user, err := a.users.GetByID(ctx, sess.UserID)
	if errors.Is(err, service.ErrNotFound) {
		return identity.User{}, service.ErrUnauthorized
	}
	if err != nil {
		return identity.User{}, fmt.Errorf("get user %q: %w", sess.UserID, err)
	}
	return user, nil
}

func (a *AuthService) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	// Logout is idempotent: a session already gone by another click, a retry,
	// or the janitor is still a successful logout.
	if err := a.sess.DeleteSession(ctx, HashToken(raw)); err != nil && !errors.Is(err, service.ErrNotFound) {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

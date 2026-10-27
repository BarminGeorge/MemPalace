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
	users   UserStore
	sess    SessionStore
	idGen   service.IDGen
	now     func() time.Time
	ttl     SessionTTL
	metrics Metrics
}

func New(users UserStore, sess SessionStore, idGen service.IDGen, ttl SessionTTL, metrics ...Metrics) *AuthService {
	m := Metrics(noopMetrics{})
	if len(metrics) > 0 && metrics[0] != nil {
		m = metrics[0]
	}
	return &AuthService{users: users, sess: sess, idGen: idGen, now: time.Now, ttl: ttl, metrics: m}
}

func (a *AuthService) RecordLoginFailure(provider string) {
	a.metrics.LoginAttempt(identity.Provider(provider), false)
}

func (a *AuthService) Login(ctx context.Context, profile OAuthProfile) (user identity.User, raw string, err error) {
	defer func() { a.metrics.LoginAttempt(profile.Provider, err == nil) }()
	if err = validateProfile(profile); err != nil {
		return identity.User{}, "", err
	}
	now := a.now()
	user, err = a.upsertUser(ctx, profile, now)
	if err != nil {
		return identity.User{}, "", err
	}
	raw, err = a.issueSession(ctx, user.ID, now)
	if err != nil {
		return identity.User{}, "", err
	}
	return user, raw, nil
}

func validateProfile(profile OAuthProfile) error {
	if err := profile.Provider.Validate(); err != nil {
		return service.ErrAuthFailed
	}
	if profile.ProviderSub == "" || profile.Email == "" {
		return service.ErrAuthFailed
	}
	if profile.Provider == identity.ProviderGoogle && !profile.EmailVerify {
		return service.ErrAuthFailed
	}
	return nil
}

func (a *AuthService) upsertUser(ctx context.Context, profile OAuthProfile, now time.Time) (identity.User, error) {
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
		return identity.User{}, fmt.Errorf("upsert user: %w", err)
	}
	return user, nil
}

func (a *AuthService) issueSession(ctx context.Context, userID string, now time.Time) (string, error) {
	raw, err := newRawToken()
	if err != nil {
		return "", err
	}
	if err := a.sess.CreateSession(ctx, identity.Session{
		TokenHash:         HashToken(raw),
		UserID:            userID,
		CreatedAt:         now,
		ExpiresAt:         now.Add(a.ttl.TTL),
		AbsoluteExpiresAt: now.Add(a.ttl.Absolute),
	}); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return raw, nil
}

func (a *AuthService) Me(ctx context.Context, raw string) (identity.User, error) {
	if raw == "" {
		return identity.User{}, service.ErrUnauthorized
	}
	now := a.now()
	sess, err := a.loadSession(ctx, raw, now)
	if err != nil {
		return identity.User{}, err
	}
	a.slideSession(ctx, sess, now)
	return a.getUser(ctx, sess.UserID)
}

func (a *AuthService) loadSession(ctx context.Context, raw string, now time.Time) (identity.Session, error) {
	sess, err := a.sess.GetSession(ctx, HashToken(raw))
	if errors.Is(err, service.ErrNotFound) {
		return identity.Session{}, service.ErrUnauthorized
	}
	if err != nil {
		return identity.Session{}, fmt.Errorf("get session: %w", err)
	}
	if sess.Expired(now) {
		if err := a.sess.DeleteSession(ctx, sess.TokenHash); err != nil {
			slog.Warn("delete expired session", "err", err)
		}
		return identity.Session{}, service.ErrUnauthorized
	}
	return sess, nil
}

func (a *AuthService) slideSession(ctx context.Context, sess identity.Session, now time.Time) {
	if a.ttl.Sliding <= 0 || !sess.ExpiresAt.Before(now.Add(a.ttl.Sliding)) {
		return
	}
	next := now.Add(a.ttl.TTL)
	if next.After(sess.AbsoluteExpiresAt) {
		next = sess.AbsoluteExpiresAt
	}
	if !next.After(sess.ExpiresAt) {
		return
	}
	if err := a.sess.TouchSession(ctx, sess.TokenHash, next); err != nil {
		slog.Warn("touch session", "err", err)
	}
}

func (a *AuthService) getUser(ctx context.Context, id string) (identity.User, error) {
	user, err := a.users.GetByID(ctx, id)
	if errors.Is(err, service.ErrNotFound) {
		return identity.User{}, service.ErrUnauthorized
	}
	if err != nil {
		return identity.User{}, fmt.Errorf("get user %q: %w", id, err)
	}
	return user, nil
}

func (a *AuthService) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	if err := a.sess.DeleteSession(ctx, HashToken(raw)); err != nil && !errors.Is(err, service.ErrNotFound) {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"mempalace/internal/domain"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrAuthFailed   = errors.New("authentication failed")
)

type SessionTTL struct {
	TTL      time.Duration
	Sliding  time.Duration
	Absolute time.Duration
}

func DefaultSessionTTL() SessionTTL {
	return SessionTTL{TTL: 7 * 24 * time.Hour, Sliding: 24 * time.Hour, Absolute: 30 * 24 * time.Hour}
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func newRawToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

type AuthService struct {
	users UserStore
	sess  SessionStore
	idGen IDGen
	now   func() time.Time
	ttl   SessionTTL
}

func NewAuth(users UserStore, sess SessionStore, idGen IDGen, ttl SessionTTL) *AuthService {
	return &AuthService{users: users, sess: sess, idGen: idGen, now: time.Now, ttl: ttl}
}

func (a *AuthService) Login(profile OAuthProfile) (domain.User, string, error) {
	if err := profile.Provider.Validate(); err != nil {
		return domain.User{}, "", ErrAuthFailed
	}
	if profile.ProviderSub == "" || profile.Email == "" {
		return domain.User{}, "", ErrAuthFailed
	}
	if profile.Provider == domain.ProviderGoogle && !profile.EmailVerify {
		return domain.User{}, "", ErrAuthFailed
	}
	now := a.now()
	user, err := a.users.Upsert(domain.User{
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
		return domain.User{}, "", err
	}
	raw, err := newRawToken()
	if err != nil {
		return domain.User{}, "", err
	}
	if err := a.sess.CreateSession(domain.Session{
		TokenHash:         HashToken(raw),
		UserID:            user.ID,
		CreatedAt:         now,
		ExpiresAt:         now.Add(a.ttl.TTL),
		AbsoluteExpiresAt: now.Add(a.ttl.Absolute),
	}); err != nil {
		return domain.User{}, "", err
	}
	return user, raw, nil
}

func (a *AuthService) Me(raw string) (domain.User, error) {
	if raw == "" {
		return domain.User{}, ErrUnauthorized
	}
	now := a.now()
	sess, err := a.sess.GetSession(HashToken(raw))
	if err != nil {
		return domain.User{}, ErrUnauthorized
	}
	if sess.Expired(now) {
		_ = a.sess.DeleteSession(sess.TokenHash)
		return domain.User{}, ErrUnauthorized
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

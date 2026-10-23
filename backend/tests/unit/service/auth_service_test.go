package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type fakeUsers struct {
	mu      sync.Mutex
	users   map[string]identity.User
	bySub   map[string]string
	getErr  error
	lastCtx context.Context
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{users: map[string]identity.User{}, bySub: map[string]string{}}
}

func (f *fakeUsers) Upsert(ctx context.Context, user identity.User) (identity.User, error) {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	key := string(user.Provider) + "|" + user.ProviderSub
	if id, ok := f.bySub[key]; ok {
		existing := f.users[id]
		existing.Email = user.Email
		existing.Name = user.Name
		existing.AvatarURL = user.AvatarURL
		existing.LastLoginAt = user.LastLoginAt
		f.users[id] = existing
		return existing, nil
	}
	f.users[user.ID] = user
	f.bySub[key] = user.ID
	return user, nil
}

func (f *fakeUsers) GetByID(ctx context.Context, id string) (identity.User, error) {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return identity.User{}, f.getErr
	}
	user, ok := f.users[id]
	if !ok {
		return identity.User{}, service.ErrNotFound
	}
	return user, nil
}

type fakeSessions struct {
	mu        sync.Mutex
	vals      map[string]identity.Session
	createErr error
	getErr    error
	deleteErr error
	lastCtx   context.Context
}

func newFakeSessions() *fakeSessions { return &fakeSessions{vals: map[string]identity.Session{}} }

func (f *fakeSessions) CreateSession(ctx context.Context, sess identity.Session) error {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return f.createErr
	}
	f.vals[sess.TokenHash] = sess
	return nil
}

func (f *fakeSessions) TouchSession(ctx context.Context, hash string, exp time.Time) error {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	sess, ok := f.vals[hash]
	if !ok {
		return service.ErrNotFound
	}
	sess.ExpiresAt = exp
	f.vals[hash] = sess
	return nil
}

func (f *fakeSessions) GetSession(ctx context.Context, hash string) (identity.Session, error) {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return identity.Session{}, f.getErr
	}
	sess, ok := f.vals[hash]
	if !ok {
		return identity.Session{}, service.ErrNotFound
	}
	return sess, nil
}

func (f *fakeSessions) DeleteSession(ctx context.Context, hash string) error {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	delete(f.vals, hash)
	return nil
}

func (f *fakeSessions) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	f.lastCtx = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	for hash, sess := range f.vals {
		if sess.Expired(now) {
			delete(f.vals, hash)
		}
	}
	return nil
}

func TestAuthLogin_PassesContextToStores(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
	ctx := context.WithValue(context.Background(), ctxKey{}, "request")

	if _, _, err := auth.Login(ctx, authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true}); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if users.lastCtx == nil || users.lastCtx.Value(ctxKey{}) != "request" {
		t.Error("user store did not receive the caller context")
	}
	if sess.lastCtx == nil || sess.lastCtx.Value(ctxKey{}) != "request" {
		t.Error("session store did not receive the caller context")
	}
}

func TestAuthLoginUpsertSameSub(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1", "u2"}}, authsvc.DefaultSessionTTL())
	profile := authsvc.OAuthProfile{Provider: identity.ProviderGoogle, ProviderSub: "sub-1", Email: "a@x.com", EmailVerify: true, Name: "A"}
	first, _, err := auth.Login(context.Background(), profile)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	profile.Email = "b@x.com"
	second, _, err := auth.Login(context.Background(), profile)
	if err != nil {
		t.Fatalf("relogin: %v", err)
	}
	if first.ID != second.ID {
		t.Errorf("same sub must keep id: %q vs %q", first.ID, second.ID)
	}
	if second.Email != "b@x.com" {
		t.Errorf("email must update, got %q", second.Email)
	}
}

func TestAuthLoginUnverifiedGoogleFails(t *testing.T) {
	auth := authsvc.New(newFakeUsers(), newFakeSessions(), &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
	_, _, err := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGoogle, ProviderSub: "s", Email: "a@x.com"})
	if !errors.Is(err, service.ErrAuthFailed) {
		t.Errorf("want ErrAuthFailed, got %v", err)
	}
}

func TestAuthMeLogout(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
	_, raw, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
	me, err := auth.Me(context.Background(), raw)
	if err != nil || me.Email != "g@x.com" {
		t.Fatalf("me: %v %+v", err, me)
	}
	_ = auth.Logout(context.Background(), raw)
	if _, err := auth.Me(context.Background(), raw); !errors.Is(err, service.ErrUnauthorized) {
		t.Errorf("after logout want ErrUnauthorized, got %v", err)
	}
}

func TestAuthLogoutAlreadyDeletedIsNoop(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
	_, raw, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
	sess.deleteErr = service.ErrNotFound

	if err := auth.Logout(context.Background(), raw); err != nil {
		t.Fatalf("logout of an absent session must be a no-op, got %v", err)
	}
}

func TestAuthMeExpired(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	ttl := authsvc.SessionTTL{TTL: time.Millisecond, Sliding: 0, Absolute: time.Hour}
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, ttl)
	_, raw, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "7", Email: "g@x.com", EmailVerify: true})
	time.Sleep(5 * time.Millisecond)
	if _, err := auth.Me(context.Background(), raw); !errors.Is(err, service.ErrUnauthorized) {
		t.Errorf("expired: want ErrUnauthorized, got %v", err)
	}
}

func TestAuthLogoutReportsStoreError(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
	_, raw, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
	cause := errors.New("db down")
	sess.deleteErr = cause

	if err := auth.Logout(context.Background(), raw); !errors.Is(err, cause) {
		t.Fatalf("want cause %v, got %v", cause, err)
	}
}

func TestAuthMeDoesNotMaskStoreErrors(t *testing.T) {
	cause := errors.New("db down")

	t.Run("session", func(t *testing.T) {
		users, sess := newFakeUsers(), newFakeSessions()
		auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
		_, raw, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
		sess.getErr = cause
		if _, err := auth.Me(context.Background(), raw); !errors.Is(err, cause) {
			t.Errorf("want cause %v, got %v", cause, err)
		} else if errors.Is(err, service.ErrUnauthorized) {
			t.Errorf("infra error must not surface as ErrUnauthorized: %v", err)
		}
	})

	t.Run("user", func(t *testing.T) {
		users, sess := newFakeUsers(), newFakeSessions()
		auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
		_, raw, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
		users.getErr = cause
		if _, err := auth.Me(context.Background(), raw); !errors.Is(err, cause) {
			t.Errorf("want cause %v, got %v", cause, err)
		} else if errors.Is(err, service.ErrUnauthorized) {
			t.Errorf("infra error must not surface as ErrUnauthorized: %v", err)
		}
	})
}

func TestAuthNoLinkByEmail(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1", "u2"}}, authsvc.DefaultSessionTTL())
	first, _, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGoogle, ProviderSub: "g-1", Email: "same@x.com", EmailVerify: true})
	second, _, _ := auth.Login(context.Background(), authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "h-1", Email: "same@x.com", EmailVerify: true})
	if first.ID == second.ID {
		t.Error("same email across providers must not link")
	}
}

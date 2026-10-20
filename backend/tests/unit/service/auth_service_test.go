package service_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type fakeUsers struct {
	mu    sync.Mutex
	users map[string]identity.User
	bySub map[string]string
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{users: map[string]identity.User{}, bySub: map[string]string{}}
}

func (f *fakeUsers) Upsert(user identity.User) (identity.User, error) {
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

func (f *fakeUsers) GetByID(id string) (identity.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[id]
	if !ok {
		return identity.User{}, service.ErrNotFound
	}
	return user, nil
}

type fakeSessions struct {
	mu   sync.Mutex
	vals map[string]identity.Session
}

func newFakeSessions() *fakeSessions { return &fakeSessions{vals: map[string]identity.Session{}} }

func (f *fakeSessions) CreateSession(sess identity.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vals[sess.TokenHash] = sess
	return nil
}

func (f *fakeSessions) TouchSession(hash string, exp time.Time) error {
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

func (f *fakeSessions) GetSession(hash string) (identity.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sess, ok := f.vals[hash]
	if !ok {
		return identity.Session{}, service.ErrNotFound
	}
	return sess, nil
}

func (f *fakeSessions) DeleteSession(hash string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.vals, hash)
	return nil
}

func (f *fakeSessions) DeleteExpiredSessions(now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for hash, sess := range f.vals {
		if sess.Expired(now) {
			delete(f.vals, hash)
		}
	}
	return nil
}

func TestAuthLoginUpsertSameSub(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1", "u2"}}, authsvc.DefaultSessionTTL())
	profile := authsvc.OAuthProfile{Provider: identity.ProviderGoogle, ProviderSub: "sub-1", Email: "a@x.com", EmailVerify: true, Name: "A"}
	first, _, err := auth.Login(profile)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	profile.Email = "b@x.com"
	second, _, err := auth.Login(profile)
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
	_, _, err := auth.Login(authsvc.OAuthProfile{Provider: identity.ProviderGoogle, ProviderSub: "s", Email: "a@x.com"})
	if !errors.Is(err, service.ErrAuthFailed) {
		t.Errorf("want ErrAuthFailed, got %v", err)
	}
}

func TestAuthMeLogout(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL())
	_, raw, _ := auth.Login(authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
	me, err := auth.Me(raw)
	if err != nil || me.Email != "g@x.com" {
		t.Fatalf("me: %v %+v", err, me)
	}
	_ = auth.Logout(raw)
	if _, err := auth.Me(raw); !errors.Is(err, service.ErrUnauthorized) {
		t.Errorf("after logout want ErrUnauthorized, got %v", err)
	}
}

func TestAuthMeExpired(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	ttl := authsvc.SessionTTL{TTL: time.Millisecond, Sliding: 0, Absolute: time.Hour}
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1"}}, ttl)
	_, raw, _ := auth.Login(authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "7", Email: "g@x.com", EmailVerify: true})
	time.Sleep(5 * time.Millisecond)
	if _, err := auth.Me(raw); !errors.Is(err, service.ErrUnauthorized) {
		t.Errorf("expired: want ErrUnauthorized, got %v", err)
	}
}

func TestAuthNoLinkByEmail(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := authsvc.New(users, sess, &fakeIDs{ids: []string{"u1", "u2"}}, authsvc.DefaultSessionTTL())
	first, _, _ := auth.Login(authsvc.OAuthProfile{Provider: identity.ProviderGoogle, ProviderSub: "g-1", Email: "same@x.com", EmailVerify: true})
	second, _, _ := auth.Login(authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "h-1", Email: "same@x.com", EmailVerify: true})
	if first.ID == second.ID {
		t.Error("same email across providers must not link")
	}
}

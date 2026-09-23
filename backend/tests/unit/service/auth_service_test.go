package service_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

type fakeUsers struct {
	mu    sync.Mutex
	users map[string]domain.User
	bySub map[string]string
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{users: map[string]domain.User{}, bySub: map[string]string{}}
}

func (f *fakeUsers) Upsert(user domain.User) (domain.User, error) {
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

func (f *fakeUsers) GetByID(id string) (domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[id]
	if !ok {
		return domain.User{}, service.ErrNotFound
	}
	return user, nil
}

type fakeSessions struct {
	mu   sync.Mutex
	vals map[string]domain.Session
}

func newFakeSessions() *fakeSessions { return &fakeSessions{vals: map[string]domain.Session{}} }

func (f *fakeSessions) CreateSession(sess domain.Session) error {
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

func (f *fakeSessions) GetSession(hash string) (domain.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sess, ok := f.vals[hash]
	if !ok {
		return domain.Session{}, service.ErrNotFound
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
	auth := service.NewAuth(users, sess, &fakeIDs{ids: []string{"u1", "u2"}}, service.DefaultSessionTTL())
	profile := service.OAuthProfile{Provider: domain.ProviderGoogle, ProviderSub: "sub-1", Email: "a@x.com", EmailVerify: true, Name: "A"}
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
	auth := service.NewAuth(newFakeUsers(), newFakeSessions(), &fakeIDs{ids: []string{"u1"}}, service.DefaultSessionTTL())
	_, _, err := auth.Login(service.OAuthProfile{Provider: domain.ProviderGoogle, ProviderSub: "s", Email: "a@x.com"})
	if !errors.Is(err, service.ErrAuthFailed) {
		t.Errorf("want ErrAuthFailed, got %v", err)
	}
}

func TestAuthMeLogout(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := service.NewAuth(users, sess, &fakeIDs{ids: []string{"u1"}}, service.DefaultSessionTTL())
	_, raw, _ := auth.Login(service.OAuthProfile{Provider: domain.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true})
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
	ttl := service.SessionTTL{TTL: time.Millisecond, Sliding: 0, Absolute: time.Hour}
	auth := service.NewAuth(users, sess, &fakeIDs{ids: []string{"u1"}}, ttl)
	_, raw, _ := auth.Login(service.OAuthProfile{Provider: domain.ProviderGitHub, ProviderSub: "7", Email: "g@x.com", EmailVerify: true})
	time.Sleep(5 * time.Millisecond)
	if _, err := auth.Me(raw); !errors.Is(err, service.ErrUnauthorized) {
		t.Errorf("expired: want ErrUnauthorized, got %v", err)
	}
}

func TestAuthNoLinkByEmail(t *testing.T) {
	users, sess := newFakeUsers(), newFakeSessions()
	auth := service.NewAuth(users, sess, &fakeIDs{ids: []string{"u1", "u2"}}, service.DefaultSessionTTL())
	first, _, _ := auth.Login(service.OAuthProfile{Provider: domain.ProviderGoogle, ProviderSub: "g-1", Email: "same@x.com", EmailVerify: true})
	second, _, _ := auth.Login(service.OAuthProfile{Provider: domain.ProviderGitHub, ProviderSub: "h-1", Email: "same@x.com", EmailVerify: true})
	if first.ID == second.ID {
		t.Error("same email across providers must not link")
	}
}

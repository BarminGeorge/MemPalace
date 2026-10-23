package service_test

import (
	"context"
	"errors"
	"testing"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type authLogin struct {
	provider identity.Provider
	success  bool
}

type fakeAuthMetrics struct {
	calls []authLogin
}

func (f *fakeAuthMetrics) LoginAttempt(provider identity.Provider, success bool) {
	f.calls = append(f.calls, authLogin{provider: provider, success: success})
}

func validGitHubProfile() authsvc.OAuthProfile {
	return authsvc.OAuthProfile{Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true}
}

func TestLoginRecordsSuccessMetric(t *testing.T) {
	metrics := &fakeAuthMetrics{}
	auth := authsvc.New(newFakeUsers(), newFakeSessions(), &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL(), metrics)

	if _, _, err := auth.Login(context.Background(), validGitHubProfile()); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if len(metrics.calls) != 1 || metrics.calls[0] != (authLogin{provider: identity.ProviderGitHub, success: true}) {
		t.Fatalf("want one successful github login, got %+v", metrics.calls)
	}
}

func TestLoginRecordsRejectedProfileMetric(t *testing.T) {
	metrics := &fakeAuthMetrics{}
	auth := authsvc.New(newFakeUsers(), newFakeSessions(), &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL(), metrics)

	_, _, err := auth.Login(context.Background(), authsvc.OAuthProfile{
		Provider: identity.ProviderGoogle, ProviderSub: "s", Email: "a@x.com", EmailVerify: false,
	})
	if !errors.Is(err, service.ErrAuthFailed) {
		t.Fatalf("want ErrAuthFailed, got %v", err)
	}
	if len(metrics.calls) != 1 || metrics.calls[0] != (authLogin{provider: identity.ProviderGoogle, success: false}) {
		t.Fatalf("want one failed google login, got %+v", metrics.calls)
	}
}

func TestLoginRecordsStoreFailureMetric(t *testing.T) {
	sess := newFakeSessions()
	sess.createErr = errors.New("db down")
	metrics := &fakeAuthMetrics{}
	auth := authsvc.New(newFakeUsers(), sess, &fakeIDs{ids: []string{"u1"}}, authsvc.DefaultSessionTTL(), metrics)

	if _, _, err := auth.Login(context.Background(), validGitHubProfile()); err == nil {
		t.Fatal("want session store error")
	}
	if len(metrics.calls) != 1 || metrics.calls[0].success {
		t.Fatalf("want one failed login, got %+v", metrics.calls)
	}
}

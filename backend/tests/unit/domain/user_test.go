package domain_test

import (
	"testing"
	"time"

	"mempalace/internal/domain/identity"
)

func TestProviderValidate(t *testing.T) {
	for _, p := range []identity.Provider{identity.ProviderGoogle, identity.ProviderGitHub} {
		if err := p.Validate(); err != nil {
			t.Errorf("%q: want valid, got %v", p, err)
		}
	}
	if err := identity.Provider("apple").Validate(); err == nil {
		t.Error("apple: want invalid")
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Now()
	sess := identity.Session{ExpiresAt: now.Add(time.Hour), AbsoluteExpiresAt: now.Add(30 * 24 * time.Hour)}
	if sess.Expired(now) {
		t.Error("fresh session must not be expired")
	}
	if (identity.Session{ExpiresAt: now.Add(-time.Minute), AbsoluteExpiresAt: now.Add(time.Hour)}).Expired(now) == false {
		t.Error("past expires_at must be expired")
	}
	if (identity.Session{ExpiresAt: now.Add(time.Hour), AbsoluteExpiresAt: now.Add(-time.Minute)}).Expired(now) == false {
		t.Error("past absolute must be expired even with live sliding window")
	}
}

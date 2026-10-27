package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/auth"
	"mempalace/internal/api/session"
	"mempalace/internal/domain/identity"
	"mempalace/internal/infra/oauth"
	authsvc "mempalace/internal/service/auth"
)

type authMetricCall struct {
	provider identity.Provider
	success  bool
}

type fakeAuthMetrics struct {
	calls []authMetricCall
}

func (f *fakeAuthMetrics) LoginAttempt(provider identity.Provider, success bool) {
	f.calls = append(f.calls, authMetricCall{provider: provider, success: success})
}

func TestLoginProviderDisabledRecordsFailedLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics := &fakeAuthMetrics{}
	engine := gin.New()
	auth.Register(engine, auth.Deps{
		Auth:      authsvc.New(nil, nil, fixedID("u1"), authsvc.DefaultSessionTTL(), metrics),
		Providers: &oauth.Providers{Pending: oauth.NewPending()},
		Cfg:       session.AuthConfig{Env: "dev"}, SessionTTL: time.Hour,
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/auth/login/google", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	if len(metrics.calls) != 1 || metrics.calls[0] != (authMetricCall{provider: identity.ProviderGoogle, success: false}) {
		t.Fatalf("want one failed google login, got %+v", metrics.calls)
	}
}

func TestCallbackProviderDisabledRecordsFailedLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics := &fakeAuthMetrics{}
	engine := gin.New()
	auth.Register(engine, auth.Deps{
		Auth:      authsvc.New(nil, nil, fixedID("u1"), authsvc.DefaultSessionTTL(), metrics),
		Providers: &oauth.Providers{Pending: oauth.NewPending()},
		Cfg:       session.AuthConfig{Env: "dev"}, SessionTTL: time.Hour,
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/auth/callback/google?state=s&code=c", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("want 302, got %d", rec.Code)
	}
	if len(metrics.calls) != 1 || metrics.calls[0] != (authMetricCall{provider: identity.ProviderGoogle, success: false}) {
		t.Fatalf("want one failed google login, got %+v", metrics.calls)
	}
}

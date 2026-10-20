package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/auth"
	"mempalace/internal/api/session"
	"mempalace/internal/domain/identity"
	"mempalace/internal/infra/memory"
	"mempalace/internal/infra/oauth"
	authsvc "mempalace/internal/service/auth"
)

type deleteFailStore struct {
	*memory.MemoryStore
	err error
}

func (s deleteFailStore) DeleteSession(context.Context, string) error { return s.err }

func TestLogoutReportsDeleteFailure(t *testing.T) {
	store := deleteFailStore{MemoryStore: memory.NewMemoryStore(), err: errors.New("db down")}
	authSvc := authsvc.New(store, store, fixedID("u1"), authsvc.DefaultSessionTTL())
	_, raw, err := authSvc.Login(context.Background(), authsvc.OAuthProfile{
		Provider: identity.ProviderGitHub, ProviderSub: "42", Email: "g@x.com", EmailVerify: true,
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	auth.Register(engine, auth.Deps{
		Auth: authSvc, Providers: &oauth.Providers{Pending: oauth.NewPending()},
		Cfg: session.AuthConfig{Env: "dev"}, SessionTTL: time.Hour,
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/auth/logout", nil)
	req.AddCookie(&http.Cookie{
		Name: session.SessionCookie, Value: raw,
		Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] != "internal error" {
		t.Errorf("want JSON internal error, got %q", rec.Body.String())
	}
}

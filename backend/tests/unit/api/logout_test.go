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
	"mempalace/internal/infra/oauth"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type logoutStore struct {
	user      identity.User
	deleteErr error
}

func (s *logoutStore) Upsert(_ context.Context, user identity.User) (identity.User, error) {
	s.user = user
	return user, nil
}

func (s *logoutStore) GetByID(context.Context, string) (identity.User, error) {
	return s.user, nil
}

func (s *logoutStore) CreateSession(context.Context, identity.Session) error { return nil }

func (s *logoutStore) TouchSession(context.Context, string, time.Time) error { return nil }

func (s *logoutStore) GetSession(context.Context, string) (identity.Session, error) {
	return identity.Session{}, service.ErrNotFound
}

func (s *logoutStore) DeleteSession(context.Context, string) error { return s.deleteErr }

func (s *logoutStore) DeleteExpiredSessions(context.Context, time.Time) error { return nil }

func TestLogoutReportsDeleteFailure(t *testing.T) {
	store := &logoutStore{deleteErr: errors.New("db down")}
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

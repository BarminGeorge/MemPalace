package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/session"
	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type failingStore struct{ err error }

func (f failingStore) Upsert(context.Context, identity.User) (identity.User, error) {
	return identity.User{}, f.err
}

func (f failingStore) GetByID(context.Context, string) (identity.User, error) {
	return identity.User{}, f.err
}

func (f failingStore) CreateSession(context.Context, identity.Session) error { return f.err }
func (f failingStore) TouchSession(context.Context, string, time.Time) error { return f.err }
func (f failingStore) GetSession(context.Context, string) (identity.Session, error) {
	return identity.Session{}, f.err
}
func (f failingStore) DeleteSession(context.Context, string) error            { return f.err }
func (f failingStore) DeleteExpiredSessions(context.Context, time.Time) error { return f.err }

type fixedID string

func (f fixedID) NewID() string { return string(f) }

func TestRequireSession_InfraErrorIs500(t *testing.T) {
	store := failingStore{err: errors.New("db down")}
	auth := authsvc.New(store, store, fixedID("u1"), authsvc.DefaultSessionTTL())

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/me", session.RequireSession(auth), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/me", nil)
	req.AddCookie(&http.Cookie{Name: session.SessionCookie, Value: "raw", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestRequireSession_MissingSessionIs401(t *testing.T) {
	store := failingStore{err: service.ErrNotFound}
	auth := authsvc.New(store, store, fixedID("u1"), authsvc.DefaultSessionTTL())

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/me", session.RequireSession(auth), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/me", nil)
	req.AddCookie(&http.Cookie{Name: session.SessionCookie, Value: "raw", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", rec.Code, rec.Body.String())
	}
}

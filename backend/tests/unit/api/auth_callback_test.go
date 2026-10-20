package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/auth"
	"mempalace/internal/api/session"
	"mempalace/internal/infra/logging"
	"mempalace/internal/infra/oauth"
	authsvc "mempalace/internal/service/auth"
)

func TestCallbackFailureLogsReason(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(&buf)).With("service.name", logging.ServiceName))
	defer slog.SetDefault(prev)

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	auth.Register(engine, auth.Deps{
		Auth:      authsvc.New(nil, nil, fixedID("u1"), authsvc.DefaultSessionTTL()),
		Providers: &oauth.Providers{Pending: oauth.NewPending()},
		Cfg:       session.AuthConfig{Env: "dev"}, SessionTTL: time.Hour,
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/auth/callback/google?state=s&code=c", nil)
	req.AddCookie(&http.Cookie{
		Name: auth.StateCookie, Value: "s",
		Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("want 302, got %d", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/login.html?error=auth_failed" {
		t.Errorf("want login redirect, got %q", got)
	}

	var line map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if raw == "" {
			continue
		}
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("log line is not JSON: %v (%q)", err, raw)
		}
	}
	if line["level"] != "warn" || line["controller"] != "auth.callback" || line["reason"] != "provider_disabled" {
		t.Fatalf("want warn auth.callback/provider_disabled, got %v", line)
	}
	if _, ok := line["code"]; ok {
		t.Error("OAuth code must never be logged")
	}
}

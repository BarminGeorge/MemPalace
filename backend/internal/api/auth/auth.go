package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/api/session"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

const StateCookie = "mp_oauth_state"

type Deps struct {
	Auth       *authsvc.AuthService
	Providers  *oauth.Providers
	Cfg        session.AuthConfig
	SessionTTL time.Duration
}

func Register(engine *gin.Engine, d Deps) {
	limiter := newRateLimit()
	engine.GET("/api/auth/login/:provider", rateLimited(limiter), handleLogin(d.Auth, d.Providers))
	engine.GET("/api/auth/callback/:provider", rateLimited(limiter), handleCallback(d.Auth, d.Providers, d.Cfg, d.SessionTTL))
	engine.GET("/api/auth/me", session.RequireSession(d.Auth), handleMe())
	engine.POST("/api/auth/logout", session.OptionalSession(d.Auth), handleLogout(d.Auth, d.Cfg))
}

func handleLogin(authSvc *authsvc.AuthService, providers *oauth.Providers) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if !providers.Enabled(provider) {
			authSvc.RecordLoginFailure(provider)
			httpx.WriteErr(c, http.StatusNotFound, "not found")
			return
		}
		state, err := oauth.NewState()
		if err != nil {
			loginFailed(authSvc, c, provider, "random", err)
			return
		}
		verifier, err := oauth.NewVerifier()
		if err != nil {
			loginFailed(authSvc, c, provider, "random", err)
			return
		}
		nonce, err := oauth.NewState()
		if err != nil {
			loginFailed(authSvc, c, provider, "random", err)
			return
		}
		providers.Pending.Put(state, verifier, nonce)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(StateCookie, state, 600, "/", "", false, true)
		url, err := providers.AuthURL(provider, state, verifier, nonce)
		if err != nil {
			loginFailed(authSvc, c, provider, "auth_url", err)
			return
		}
		c.Redirect(http.StatusFound, url)
	}
}

func loginFailed(authSvc *authsvc.AuthService, c *gin.Context, provider, reason string, err error) {
	authSvc.RecordLoginFailure(provider)
	slog.Default().Error("auth login failed",
		"controller", "auth.login", "path", c.Request.URL.Path,
		"provider", provider, "reason", reason, "err", err)
	httpx.WriteErr(c, http.StatusInternalServerError, "internal error")
}

func handleCallback(authSvc *authsvc.AuthService, providers *oauth.Providers, cfg session.AuthConfig, sessionTTL time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if !providers.Enabled(provider) {
			authSvc.RecordLoginFailure(provider)
			callbackFailed(c, provider, "provider_disabled", nil)
			return
		}
		state := c.Query("state")
		code := c.Query("code")
		cookieState, _ := c.Cookie(StateCookie)
		if state == "" || code == "" || cookieState == "" || state != cookieState {
			authSvc.RecordLoginFailure(provider)
			callbackFailed(c, provider, "invalid_state", nil)
			return
		}
		verifier, nonce, ok := providers.Pending.Take(state)
		if !ok {
			authSvc.RecordLoginFailure(provider)
			callbackFailed(c, provider, "flow_expired", nil)
			return
		}
		profile, err := providers.Exchange(c.Request.Context(), provider, code, verifier, nonce)
		if err != nil {
			authSvc.RecordLoginFailure(provider)
			callbackFailed(c, provider, exchangeReason(err), err)
			return
		}
		_, raw, err := authSvc.Login(c.Request.Context(), profile)
		if err != nil {
			callbackFailed(c, provider, loginReason(err), err)
			return
		}
		session.SetCookie(c, cfg.Env, raw, sessionTTL)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(StateCookie, "", -1, "/", "", false, true)
		c.Redirect(http.StatusFound, "/setup.html")
	}
}

// callbackFailed keeps the public redirect generic (no reason leaks to the
// browser) while recording the real cause with the request's controller.
// User-side rejections are warnings; infrastructure failures are errors.
func callbackFailed(c *gin.Context, provider, reason string, err error) {
	attrs := []any{
		"controller", "auth.callback", "path", c.Request.URL.Path,
		"provider", provider, "reason", reason,
	}
	if err == nil || errors.Is(err, service.ErrAuthFailed) {
		if err != nil {
			attrs = append(attrs, "err", err)
		}
		slog.Default().Warn("auth flow failed", attrs...)
	} else {
		attrs = append(attrs, "err", err)
		slog.Default().Error("auth flow failed", attrs...)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(StateCookie, "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login.html?error=auth_failed")
}

func exchangeReason(err error) string {
	if errors.Is(err, service.ErrAuthFailed) {
		return "provider_rejected"
	}
	return "provider_unavailable"
}

func loginReason(err error) string {
	if errors.Is(err, service.ErrAuthFailed) {
		return "profile_rejected"
	}
	return "login_failed"
}

func handleMe() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := session.CurrentUser(c)
		httpx.WriteJSON(c, http.StatusOK, gin.H{
			"id":         user.ID,
			"provider":   string(user.Provider),
			"email":      user.Email,
			"name":       user.Name,
			"avatar_url": user.AvatarURL,
		})
	}
}

func handleLogout(authSvc *authsvc.AuthService, cfg session.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Logout stays idempotent at the HTTP edge too: a stale or already
		// cleared cookie still answers 200 and clears the cookie again.
		if raw, err := c.Cookie(session.SessionCookie); err == nil && raw != "" {
			if err := authSvc.Logout(c.Request.Context(), raw); err != nil {
				httpx.WriteServiceErr(c, err)
				return
			}
		}
		session.ClearCookie(c, cfg.Env)
		httpx.WriteJSON(c, http.StatusOK, gin.H{"ok": true})
	}
}

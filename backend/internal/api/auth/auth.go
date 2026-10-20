package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/api/session"
	"mempalace/internal/infra/oauth"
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
	engine.GET("/api/auth/login/:provider", rateLimited(limiter), handleLogin(d.Providers))
	engine.GET("/api/auth/callback/:provider", rateLimited(limiter), handleCallback(d.Auth, d.Providers, d.Cfg, d.SessionTTL))
	engine.GET("/api/auth/me", session.RequireSession(d.Auth), handleMe())
	engine.POST("/api/auth/logout", session.RequireSession(d.Auth), handleLogout(d.Auth, d.Cfg))
}

func handleLogin(providers *oauth.Providers) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if !providers.Enabled(provider) {
			httpx.WriteErr(c, http.StatusNotFound, "not found")
			return
		}
		state, err := oauth.NewState()
		if err != nil {
			httpx.WriteErr(c, http.StatusInternalServerError, "internal error")
			return
		}
		verifier, err := oauth.NewVerifier()
		if err != nil {
			httpx.WriteErr(c, http.StatusInternalServerError, "internal error")
			return
		}
		nonce, err := oauth.NewState()
		if err != nil {
			httpx.WriteErr(c, http.StatusInternalServerError, "internal error")
			return
		}
		providers.Pending.Put(state, verifier, nonce)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(StateCookie, state, 600, "/", "", false, true)
		url, err := providers.AuthURL(provider, state, verifier, nonce)
		if err != nil {
			httpx.WriteErr(c, http.StatusNotFound, "not found")
			return
		}
		c.Redirect(http.StatusFound, url)
	}
}

func handleCallback(authSvc *authsvc.AuthService, providers *oauth.Providers, cfg session.AuthConfig, sessionTTL time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if !providers.Enabled(provider) {
			c.Redirect(http.StatusFound, "/login.html?error=auth_failed")
			return
		}
		state := c.Query("state")
		code := c.Query("code")
		cookieState, _ := c.Cookie(StateCookie)
		if state == "" || code == "" || cookieState == "" || state != cookieState {
			c.Redirect(http.StatusFound, "/login.html?error=auth_failed")
			return
		}
		verifier, nonce, ok := providers.Pending.Take(state)
		if !ok {
			c.Redirect(http.StatusFound, "/login.html?error=auth_failed")
			return
		}
		profile, err := providers.Exchange(c.Request.Context(), provider, code, verifier, nonce)
		if err != nil {
			c.Redirect(http.StatusFound, "/login.html?error=auth_failed")
			return
		}
		_, raw, err := authSvc.Login(profile)
		if err != nil {
			c.Redirect(http.StatusFound, "/login.html?error=auth_failed")
			return
		}
		session.SetCookie(c, cfg.Env, raw, sessionTTL)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(StateCookie, "", -1, "/", "", false, true)
		c.Redirect(http.StatusFound, "/setup.html")
	}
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
		if raw, err := c.Cookie(session.SessionCookie); err == nil {
			_ = authSvc.Logout(raw)
		}
		session.ClearCookie(c, cfg.Env)
		httpx.WriteJSON(c, http.StatusOK, gin.H{"ok": true})
	}
}

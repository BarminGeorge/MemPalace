package api

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/service"
)

const (
	SessionCookie = "mp_session"
	StateCookie   = "mp_oauth_state"
)

type AuthConfig struct {
	BaseURL string
	Env     string
}

func secureCookies(env string) bool { return env != "dev" }

func registerAuthRoutes(engine *gin.Engine, d Deps) {
	limiter := newRateLimit()
	engine.GET("/api/auth/login/:provider", rateLimited(limiter), handleLogin(d.Providers))
	engine.GET("/api/auth/callback/:provider", rateLimited(limiter), handleCallback(d.Auth, d.Providers, d.AuthCfg, d.SessionTTL))
	engine.GET("/api/auth/me", RequireSession(d.Auth), handleMe())
	engine.POST("/api/auth/logout", RequireSession(d.Auth), handleLogout(d.Auth, d.AuthCfg))
}

func RequireSession(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := c.Cookie(SessionCookie)
		if err != nil || raw == "" {
			writeErr(c, http.StatusUnauthorized, "unauthorized")
			c.Abort()
			return
		}
		user, err := authSvc.Me(raw)
		if err != nil {
			writeErr(c, http.StatusUnauthorized, "unauthorized")
			c.Abort()
			return
		}
		c.Set("user", user)
		c.Next()
	}
}

func currentUser(c *gin.Context) domain.User {
	if value, ok := c.Get("user"); ok {
		if user, ok := value.(domain.User); ok {
			return user
		}
	}
	return domain.User{}
}

func setSessionCookie(c *gin.Context, env, raw string, ttl time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, raw, int(ttl.Seconds()), "/", "", secureCookies(env), true)
}

func clearSessionCookie(c *gin.Context, env string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, "", -1, "/", "", secureCookies(env), true)
}

type rateLimit struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newRateLimit() *rateLimit { return &rateLimit{hits: map[string][]time.Time{}} }

func (l *rateLimit) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cut := now.Add(-time.Minute)
	kept := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 30 {
		l.hits[ip] = kept
		return false
	}
	if len(kept) == 0 {
		delete(l.hits, ip)
	}
	l.hits[ip] = append(kept, now)
	return true
}

func rateLimited(l *rateLimit) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP()) {
			writeErr(c, http.StatusTooManyRequests, "too many requests")
			c.Abort()
			return
		}
		c.Next()
	}
}

func handleLogin(providers *oauth.Providers) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		if !providers.Enabled(provider) {
			writeErr(c, http.StatusNotFound, "not found")
			return
		}
		state, err := oauth.NewState()
		if err != nil {
			writeErr(c, http.StatusInternalServerError, "internal error")
			return
		}
		verifier, err := oauth.NewVerifier()
		if err != nil {
			writeErr(c, http.StatusInternalServerError, "internal error")
			return
		}
		nonce, err := oauth.NewState()
		if err != nil {
			writeErr(c, http.StatusInternalServerError, "internal error")
			return
		}
		providers.Pending.Put(state, verifier, nonce)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(StateCookie, state, 600, "/", "", false, true)
		url, err := providers.AuthURL(provider, state, verifier, nonce)
		if err != nil {
			writeErr(c, http.StatusNotFound, "not found")
			return
		}
		c.Redirect(http.StatusFound, url)
	}
}

func handleCallback(authSvc *service.AuthService, providers *oauth.Providers, cfg AuthConfig, sessionTTL time.Duration) gin.HandlerFunc {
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
		setSessionCookie(c, cfg.Env, raw, sessionTTL)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(StateCookie, "", -1, "/", "", false, true)
		c.Redirect(http.StatusFound, "/setup.html")
	}
}

func handleMe() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := currentUser(c)
		writeJSON(c, http.StatusOK, gin.H{
			"id":         user.ID,
			"provider":   string(user.Provider),
			"email":      user.Email,
			"name":       user.Name,
			"avatar_url": user.AvatarURL,
		})
	}
}

func handleLogout(authSvc *service.AuthService, cfg AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if raw, err := c.Cookie(SessionCookie); err == nil {
			_ = authSvc.Logout(raw)
		}
		clearSessionCookie(c, cfg.Env)
		writeJSON(c, http.StatusOK, gin.H{"ok": true})
	}
}

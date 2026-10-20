package session

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

const SessionCookie = "mp_session"

type AuthConfig struct {
	BaseURL string
	Env     string
}

func secureCookies(env string) bool { return env != "dev" }

func RequireSession(authSvc *authsvc.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := c.Cookie(SessionCookie)
		if err != nil || raw == "" {
			httpx.WriteErr(c, http.StatusUnauthorized, "unauthorized")
			c.Abort()
			return
		}
		user, err := authSvc.Me(c.Request.Context(), raw)
		if errors.Is(err, service.ErrUnauthorized) {
			httpx.WriteErr(c, http.StatusUnauthorized, "unauthorized")
			c.Abort()
			return
		}
		if err != nil {
			httpx.WriteServiceErr(c, err)
			c.Abort()
			return
		}
		c.Set("user", user)
		c.Next()
	}
}

// OptionalSession attaches the user when the cookie still resolves, but never
// rejects the request. Logout uses it so a stale session is still logged with
// the acting user when possible, while an absent one stays a successful no-op.
func OptionalSession(authSvc *authsvc.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if raw, err := c.Cookie(SessionCookie); err == nil && raw != "" {
			if user, err := authSvc.Me(c.Request.Context(), raw); err == nil {
				c.Set("user", user)
			}
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) identity.User {
	if value, ok := c.Get("user"); ok {
		if user, ok := value.(identity.User); ok {
			return user
		}
	}
	return identity.User{}
}

// MustUser is for handlers mounted behind RequireSession: if the middleware
// invariant is broken, fail fast (500 + panic log) instead of writing an
// ownerless round.
func MustUser(c *gin.Context) identity.User {
	user := CurrentUser(c)
	if user.ID == "" {
		panic("session.MustUser called without an authenticated user")
	}
	return user
}

func SetCookie(c *gin.Context, env, raw string, ttl time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, raw, int(ttl.Seconds()), "/", "", secureCookies(env), true)
}

func ClearCookie(c *gin.Context, env string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, "", -1, "/", "", secureCookies(env), true)
}

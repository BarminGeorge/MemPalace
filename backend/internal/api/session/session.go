package session

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/domain/identity"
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
		user, err := authSvc.Me(raw)
		if err != nil {
			httpx.WriteErr(c, http.StatusUnauthorized, "unauthorized")
			c.Abort()
			return
		}
		c.Set("user", user)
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

func SetCookie(c *gin.Context, env, raw string, ttl time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, raw, int(ttl.Seconds()), "/", "", secureCookies(env), true)
}

func ClearCookie(c *gin.Context, env string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, "", -1, "/", "", secureCookies(env), true)
}

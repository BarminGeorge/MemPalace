package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"mempalace/internal/api/auth"
	"mempalace/internal/api/meta"
	"mempalace/internal/api/middleware"
	"mempalace/internal/api/rounds"
	"mempalace/internal/api/session"
	"mempalace/internal/api/static"
	"mempalace/internal/domain/game"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/infra/tracing"
	authsvc "mempalace/internal/service/auth"
	roundsvc "mempalace/internal/service/rounds"
)

type HTTPMetrics interface {
	RequestStarted()
	RequestFinished(method, route, status string, seconds float64)
}

type Deps struct {
	Rounds    *roundsvc.Service
	Auth      *authsvc.AuthService
	Providers *oauth.Providers
	AuthCfg   session.AuthConfig
	Metrics   HTTPMetrics

	SessionTTL  time.Duration
	CheckHealth func(context.Context) bool
	WebDir      string

	Limits        game.Limits
	AuthProviders []string
	Version       string
	Instance      string
}

func NewMux(d Deps) http.Handler {
	engine := gin.New()
	engine.HandleMethodNotAllowed = true
	engine.Use(
		otelgin.Middleware(tracing.ServiceName),
		middleware.Metrics(d.Metrics),
		middleware.RecoveryLogger(),
		middleware.RequestLogger(),
	)
	_ = engine.SetTrustedProxies([]string{
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16",
	})
	auth.Register(engine, auth.Deps{
		Auth: d.Auth, Providers: d.Providers, Cfg: d.AuthCfg, SessionTTL: d.SessionTTL,
	})
	rounds.Register(engine, rounds.Deps{Rounds: d.Rounds, Auth: d.Auth, Limits: d.Limits})
	meta.Register(engine, meta.Deps{
		Limits: d.Limits, AuthProviders: d.AuthProviders, Version: d.Version,
		Instance: d.Instance, CheckHealth: d.CheckHealth,
	})
	static.Register(engine, d.WebDir)
	return engine
}

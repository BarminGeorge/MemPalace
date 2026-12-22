package serverless

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/meta"
	"mempalace/internal/api/rounds"
	"mempalace/internal/domain/game"
	"mempalace/internal/infra/random"
	roundsvc "mempalace/internal/service/rounds"
)

func New(store roundsvc.RoundStore, version, replica string) http.Handler {
	limits := game.DefaultLimits()
	svc := roundsvc.New(store, random.CryptoRand{}, random.UUIDv7Gen{}, limits, 15*time.Minute)
	engine := gin.New()
	_ = engine.SetTrustedProxies(nil)
	engine.Use(gin.Recovery())
	engine.Use(func(c *gin.Context) {
		c.Header("X-MemPalace-Replica", replica)
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	rounds.RegisterAnonymous(engine, svc, limits)
	meta.RegisterApp(engine, meta.Deps{Limits: limits, Version: version, Instance: replica})
	return engine
}

package rounds

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mempalace/internal/api/httpx"
	"mempalace/internal/api/session"
	"mempalace/internal/domain/game"
	authsvc "mempalace/internal/service/auth"
	roundsvc "mempalace/internal/service/rounds"
)

type Deps struct {
	Rounds *roundsvc.Service
	Auth   *authsvc.AuthService
	Limits game.Limits
}

func Register(engine *gin.Engine, d Deps) {
	requireAuth := session.RequireSession(d.Auth)
	userID := func(c *gin.Context) string { return session.MustUser(c).ID }
	engine.POST("/api/rounds", requireAuth, handleCreate(d.Rounds, d.Limits, userID))
	engine.POST("/api/rounds/:id/check", requireAuth, handleCheck(d.Rounds, userID))
}

func RegisterAnonymous(engine *gin.Engine, svc *roundsvc.Service, limits game.Limits) {
	owner := func(*gin.Context) string { return "" }
	engine.POST("/api/rounds", handleCreate(svc, limits, owner))
	engine.POST("/api/rounds/:id/check", handleCheck(svc, owner))
}

func handleCreate(svc *roundsvc.Service, limits game.Limits, owner func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateRoundRequest
		if err := req.Bind(c, limits); err != nil {
			httpx.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		round, err := svc.CreateRound(c.Request.Context(), owner(c), game.Type(req.Type), req.Length, req.MemorizeSec)
		if err != nil {
			httpx.WriteServiceErr(c, err)
			return
		}
		httpx.WriteJSON(c, http.StatusCreated, gin.H{
			"id":           round.ID,
			"type":         string(round.Type),
			"length":       round.Length,
			"memorize_sec": round.MemorizeSec,
			"display":      round.Expected,
		})
	}
}

func handleCheck(svc *roundsvc.Service, owner func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			httpx.WriteErr(c, http.StatusNotFound, "round not found or expired")
			return
		}
		var req CheckRequest
		if err := req.Bind(c); err != nil {
			httpx.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		result, err := svc.CheckRound(c.Request.Context(), owner(c), id.String(), req.Answer)
		if err != nil {
			httpx.WriteServiceErr(c, err)
			return
		}
		httpx.WriteJSON(c, http.StatusOK, gin.H{
			"success":  result.Success,
			"expected": result.Expected,
			"actual":   result.Actual,
			"diff":     result.Diff,
		})
	}
}

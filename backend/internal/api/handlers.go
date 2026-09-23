package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

func handleCreate(svc *service.Service, limits domain.Limits) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateRoundRequest
		if err := req.Bind(c, limits); err != nil {
			writeErr(c, http.StatusBadRequest, err.Error())
			return
		}
		round, err := svc.CreateRound(currentUser(c).ID, domain.Type(req.Type), req.Length, req.MemorizeSec)
		if err != nil {
			writeServiceErr(c, err)
			return
		}
		writeJSON(c, http.StatusCreated, gin.H{
			"id":           round.ID,
			"type":         string(round.Type),
			"length":       round.Length,
			"memorize_sec": round.MemorizeSec,
			"display":      round.Expected,
		})
	}
}

func handleCheck(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			writeErr(c, http.StatusNotFound, "round not found or expired")
			return
		}
		var req CheckRequest
		if err := req.Bind(c); err != nil {
			writeErr(c, http.StatusBadRequest, err.Error())
			return
		}
		result, err := svc.CheckRound(currentUser(c).ID, id, req.Answer)
		if err != nil {
			writeServiceErr(c, err)
			return
		}
		writeJSON(c, http.StatusOK, gin.H{
			"success":  result.Success,
			"expected": result.Expected,
			"actual":   result.Actual,
			"diff":     result.Diff,
		})
	}
}

func handleHealth(checkHealth func() bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checkHealth != nil && !checkHealth() {
			writeErr(c, http.StatusServiceUnavailable, "db not ready")
			return
		}
		writeJSON(c, http.StatusOK, gin.H{"ok": true})
	}
}

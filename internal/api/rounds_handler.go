package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

type createRequest struct {
	Type        string `json:"type"`
	Length      int    `json:"length"`
	MemorizeSec int    `json:"memorize_sec"`
}

func handleCreate(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeErr(w, 400, "invalid JSON body")
			return
		}
		round, err := svc.CreateRound(domain.Type(req.Type), req.Length, req.MemorizeSec)
		if err != nil {
			if errors.Is(err, service.ErrValidation) {
				writeErr(w, 400, validationMsg(err))
				return
			}
			writeErr(w, 500, "internal error")
			return
		}
		writeJSON(w, 201, map[string]any{
			"id":           round.ID,
			"type":         string(round.Type),
			"length":       round.Length,
			"memorize_sec": round.MemorizeSec,
			"display":      round.Expected,
		})
	}
}

type checkRequest struct {
	Answer []string `json:"answer"`
}

func handleCheck(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			writeErr(w, 404, "round not found or expired")
			return
		}
		var req checkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, "invalid JSON body")
			return
		}
		if req.Answer == nil {
			writeErr(w, 400, "answer must be an array")
			return
		}
		res, err := svc.CheckRound(id, req.Answer)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrNotFound):
				writeErr(w, 404, "round not found or expired")
			case errors.Is(err, service.ErrValidation):
				writeErr(w, 400, validationMsg(err))
			default:
				writeErr(w, 500, "internal error")
			}
			return
		}
		writeJSON(w, 200, map[string]any{
			"success":  res.Success,
			"expected": res.Expected,
			"actual":   res.Actual,
			"diff":     res.Diff,
		})
	}
}

func validationMsg(err error) string {
	// errors.Join(errValidation, detail) renders as "validation error\n<detail>".
	// Return only the detail for a clean EN message per spec.
	msg := err.Error()
	if i := lastNewline(msg); i >= 0 {
		if tail := msg[i+1:]; tail != "" {
			return tail
		}
	}
	return msg
}

func lastNewline(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '\n' {
			return i
		}
	}
	return -1
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

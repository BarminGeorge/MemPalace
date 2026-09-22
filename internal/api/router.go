package api

import (
	"log/slog"
	"net/http"
	"time"

	"mempalace/internal/service"
)

// NewMux wires routes: POST /api/rounds, POST /api/rounds/{id}/check, GET /healthz, static /.
func NewMux(svc *service.Service, health func() bool, webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rounds", handleCreate(svc))
	mux.HandleFunc("POST /api/rounds/{id}/check", handleCheck(svc))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if health != nil && !health() {
			writeErr(w, 503, "db not ready")
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /", serveStatic(webDir))
	return withLogging(mux)
}

func withLogging(next http.Handler) http.Handler {
	log := slog.Default()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "ms", time.Since(start).Milliseconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// serveStatic serves web/ SPA: exact files + fallback to index.html for GET /.
func serveStatic(webDir string) http.HandlerFunc {
	if webDir == "" {
		webDir = "web"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			// Block path traversal, serve only known static assets.
			p := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
			if strings.Contains(p, "..") {
				http.NotFound(w, r)
				return
			}
			switch filepath.Ext(p) {
			case ".js", ".css", ".png", ".ico", ".svg":
				full := filepath.Join(webDir, p)
				if st, err := os.Stat(full); err == nil && !st.IsDir() {
					http.ServeFile(w, r, full)
					return
				}
				http.NotFound(w, r)
				return
			default:
				http.NotFound(w, r)
				return
			}
		}
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	}
}

package static

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
)

func Register(engine *gin.Engine, webDir string) {
	engine.GET("/", serveRoot(webDir))
	engine.NoRoute(serveStatic(webDir))
	engine.NoMethod(methodNotAllowed)
}

func serveRoot(webDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		servePage(c, filepath.Join(resolveDir(webDir), "login.html"))
	}
}

func serveStatic(webDir string) gin.HandlerFunc {
	dir := resolveDir(webDir)
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			httpx.WriteErr(c, http.StatusNotFound, "not found")
			return
		}
		rel := filepath.Clean(strings.TrimPrefix(c.Request.URL.Path, "/"))
		if strings.Contains(rel, "..") || !allowedAsset(rel) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		full := filepath.Join(dir, rel)
		info, err := os.Stat(full)
		if err != nil || info.IsDir() {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		if strings.HasSuffix(rel, ".html") {
			servePage(c, full)
			return
		}
		c.File(full)
	}
}

func methodNotAllowed(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/") {
		httpx.WriteErr(c, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	c.AbortWithStatus(http.StatusMethodNotAllowed)
}

func resolveDir(webDir string) string {
	if webDir == "" {
		return "web"
	}
	return webDir
}

func allowedAsset(rel string) bool {
	switch filepath.Ext(rel) {
	case ".html", ".js", ".css", ".png", ".ico", ".svg":
		return true
	default:
		return false
	}
}

func servePage(c *gin.Context, path string) {
	c.Header("Cache-Control", "no-store")
	c.File(path)
}

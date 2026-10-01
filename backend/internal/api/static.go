package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// registerStaticRoutes serves the SPA entry point plus whitelisted assets.
func registerStaticRoutes(engine *gin.Engine, d Deps) {
	engine.GET("/", serveRoot(d.WebDir))
	engine.NoRoute(serveStatic(d.WebDir))
}

func serveRoot(webDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		servePage(c, filepath.Join(resolveDir(webDir), "login.html"))
	}
}

// serveStatic serves whitelisted assets, rejecting path traversal and
// directory reads; HTML pages go through servePage for no-store headers.
func serveStatic(webDir string) gin.HandlerFunc {
	dir := resolveDir(webDir)
	return func(c *gin.Context) {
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

// servePage serves HTML with Cache-Control: no-store so Back-button
// restores cannot replay a memorization sequence.
func servePage(c *gin.Context, path string) {
	c.Header("Cache-Control", "no-store")
	c.File(path)
}

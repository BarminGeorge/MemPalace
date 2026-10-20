package auth

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
)

type rateLimit struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newRateLimit() *rateLimit { return &rateLimit{hits: map[string][]time.Time{}} }

func (l *rateLimit) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cut := now.Add(-time.Minute)
	kept := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 30 {
		l.hits[ip] = kept
		return false
	}
	if len(kept) == 0 {
		delete(l.hits, ip)
	}
	l.hits[ip] = append(kept, now)
	return true
}

func rateLimited(l *rateLimit) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP()) {
			c.Header("Retry-After", "60")
			httpx.WriteErr(c, http.StatusTooManyRequests, "too many requests")
			c.Abort()
			return
		}
		c.Next()
	}
}

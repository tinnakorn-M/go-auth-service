package middleware

import (
	"fmt"
	"sync"
	"time"

	"go-auth-service/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type limiterEntry struct {
	count      int
	resetAt    time.Time
	lastAccess time.Time
}

func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		entries = map[string]*limiterEntry{}
	)

	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()

		mu.Lock()
		entry, ok := entries[key]
		if !ok || now.After(entry.resetAt) {
			entry = &limiterEntry{count: 0, resetAt: now.Add(window), lastAccess: now}
			entries[key] = entry
		}

		entry.count++
		entry.lastAccess = now
		count := entry.count
		resetAt := entry.resetAt

		for ip, stored := range entries {
			if now.Sub(stored.lastAccess) > window*2 {
				delete(entries, ip)
			}
		}
		mu.Unlock()

		c.Header("X-RateLimit-Limit", itoa(maxRequests))
		c.Header("X-RateLimit-Remaining", itoa(maxRequests-count))
		c.Header("X-RateLimit-Reset", resetAt.UTC().Format(time.RFC3339))

		if count > maxRequests {
			response.Error(c, 429, "rate_limited", "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

func itoa(value int) string {
	return fmt.Sprintf("%d", value)
}

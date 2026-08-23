package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

func RateLimit(rate, burst float64) gin.HandlerFunc {
	var mu sync.Mutex
	buckets := map[string]bucket{}
	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()
		mu.Lock()
		b := buckets[key]
		if b.last.IsZero() {
			b = bucket{tokens: burst, last: now}
		}
		b.tokens += now.Sub(b.last).Seconds() * rate
		if b.tokens > burst {
			b.tokens = burst
		}
		b.last = now
		if b.tokens < 1 {
			buckets[key] = b
			mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": "RATE_LIMITED", "message": "请求过于频繁", "field_errors": gin.H{}, "request_id": c.GetString(RequestIDKey)})
			return
		}
		b.tokens--
		buckets[key] = b
		mu.Unlock()
		c.Next()
	}
}

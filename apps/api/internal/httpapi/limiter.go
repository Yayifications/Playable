package httpapi

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type windowEntry struct {
	count   int
	started time.Time
}

type fixedWindowLimiter struct {
	mu      sync.Mutex
	entries map[string]windowEntry
}

func newFixedWindowLimiter() *fixedWindowLimiter {
	return &fixedWindowLimiter{entries: make(map[string]windowEntry)}
}

func (limiter *fixedWindowLimiter) allow(key string, limit int, now time.Time) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	entry := limiter.entries[key]
	if entry.started.IsZero() || now.Sub(entry.started) >= time.Minute {
		limiter.entries[key] = windowEntry{count: 1, started: now}
		return true
	}
	if entry.count >= limit {
		return false
	}
	entry.count++
	limiter.entries[key] = entry
	return true
}

func rateLimit(limiter *fixedWindowLimiter, category string, limit int) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		identity, ok := contextIdentity(ctx)
		if !ok {
			ctx.Next()
			return
		}
		now := time.Now()
		identityKey := category + ":identity:" + uuidText(identity)
		ipKey := category + ":ip:" + ctx.ClientIP()
		if !limiter.allow(identityKey, limit, now) || !limiter.allow(ipKey, limit, now) {
			securityEvent("rate_limit_exceeded", "category", category)
			ctx.Header("Retry-After", "60")
			writeError(ctx, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many actions. Try again in a minute.")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

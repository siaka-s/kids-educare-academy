package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// IPRateLimiter limits how often each client IP may call a route.
// Each IP gets a token bucket: `burst` requests at once, then one more
// every `every`. Counters live in memory, which suits a single server.
type IPRateLimiter struct {
	mu          sync.Mutex
	visitors    map[string]*visitor
	every       time.Duration
	burst       int
	idleTTL     time.Duration // forget an IP idle this long (its bucket is full again)
	lastCleanup time.Time
	now         func() time.Time
}

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewIPRateLimiter allows `burst` requests per IP, then one every `every`.
func NewIPRateLimiter(every time.Duration, burst int) *IPRateLimiter {
	return &IPRateLimiter{
		visitors: map[string]*visitor{},
		every:    every,
		burst:    burst,
		idleTTL:  every * time.Duration(burst),
		now:      time.Now,
	}
}

// Allow reports whether ip may make one more request now.
func (l *IPRateLimiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.forgetIdle(now)

	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{limiter: rate.NewLimiter(rate.Every(l.every), l.burst)}
		l.visitors[ip] = v
	}
	v.lastSeen = now
	return v.limiter.AllowN(now, 1)
}

// forgetIdle drops IPs idle for longer than idleTTL, at most once a minute,
// so memory does not grow with every visitor. The caller holds l.mu.
func (l *IPRateLimiter) forgetIdle(now time.Time) {
	if now.Sub(l.lastCleanup) < time.Minute {
		return
	}
	l.lastCleanup = now
	for ip, v := range l.visitors {
		if now.Sub(v.lastSeen) > l.idleTTL {
			delete(l.visitors, ip)
		}
	}
}

// Middleware answers 429 Too Many Requests when the client IP is over its limit.
func (l *IPRateLimiter) Middleware() gin.HandlerFunc {
	retryAfter := strconv.Itoa(int(l.every.Seconds()))
	return func(c *gin.Context) {
		if !l.Allow(c.ClientIP()) {
			slog.Warn("rate limit reached", "path", c.FullPath())
			c.Header("Retry-After", retryAfter)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests. Please wait a few minutes or call us.",
			})
			return
		}
		c.Next()
	}
}

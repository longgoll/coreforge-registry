package middlewares

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiterConfig holds rate limiting configuration.
type RateLimiterConfig struct {
	// Maximum number of requests allowed within the window.
	MaxRequests int
	// Time window for rate limiting.
	Window time.Duration
}

// visitor tracks request count and window expiry per IP.
type visitor struct {
	count    int
	expireAt time.Time
}

// rateLimiterStore stores per-IP rate limit data.
type rateLimiterStore struct {
	mu       sync.Mutex
	visitors map[string]*visitor
}

func newStore() *rateLimiterStore {
	store := &rateLimiterStore{
		visitors: make(map[string]*visitor),
	}
	// Cleanup expired entries every minute
	go store.cleanup()
	return store
}

func (s *rateLimiterStore) cleanup() {
	for {
		time.Sleep(time.Minute)
		s.mu.Lock()
		for ip, v := range s.visitors {
			if time.Now().After(v.expireAt) {
				delete(s.visitors, ip)
			}
		}
		s.mu.Unlock()
	}
}

func (s *rateLimiterStore) isAllowed(ip string, config RateLimiterConfig) (bool, int, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, exists := s.visitors[ip]
	now := time.Now()

	if !exists || now.After(v.expireAt) {
		// New window
		s.visitors[ip] = &visitor{
			count:    1,
			expireAt: now.Add(config.Window),
		}
		return true, config.MaxRequests - 1, now.Add(config.Window)
	}

	if v.count >= config.MaxRequests {
		return false, 0, v.expireAt
	}

	v.count++
	remaining := config.MaxRequests - v.count
	return true, remaining, v.expireAt
}

// RateLimiter returns a Gin middleware that limits requests per IP.
//
// Usage:
//
//	// General API: 100 requests per 15 minutes
//	r.Use(middlewares.RateLimiter(middlewares.RateLimiterConfig{
//	    MaxRequests: 100,
//	    Window:      15 * time.Minute,
//	}))
//
//	// Auth endpoints: 10 requests per 15 minutes
//	auth := r.Group("/auth")
//	auth.Use(middlewares.RateLimiter(middlewares.RateLimiterConfig{
//	    MaxRequests: 10,
//	    Window:      15 * time.Minute,
//	}))
func RateLimiter(config RateLimiterConfig) gin.HandlerFunc {
	store := newStore()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		allowed, remaining, resetAt := store.isAllowed(ip, config)

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", config.MaxRequests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("X-RateLimit-Reset", resetAt.Format(time.RFC3339))

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"status":     429,
				"error":      "Too Many Requests",
				"message":    "You have exceeded the rate limit. Please try again later.",
				"retryAfter": int(time.Until(resetAt).Seconds()),
			})
			return
		}

		c.Next()
	}
}

// APIRateLimiter creates a rate limiter with sensible API defaults.
// 100 requests per 15 minutes per IP.
func APIRateLimiter() gin.HandlerFunc {
	return RateLimiter(RateLimiterConfig{
		MaxRequests: 100,
		Window:      15 * time.Minute,
	})
}

// AuthRateLimiter creates a stricter rate limiter for auth endpoints.
// 10 requests per 15 minutes per IP.
func AuthRateLimiter() gin.HandlerFunc {
	return RateLimiter(RateLimiterConfig{
		MaxRequests: 10,
		Window:      15 * time.Minute,
	})
}

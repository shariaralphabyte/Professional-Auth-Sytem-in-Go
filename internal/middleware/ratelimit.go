package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/professional-auth-system/internal/database"
	"github.com/professional-auth-system/internal/security"
)

type RateLimiter struct {
	redis *database.RedisClient
}

func NewRateLimiter(redis *database.RedisClient) *RateLimiter {
	return &RateLimiter{redis: redis}
}

// LimitByIP rate limits requests by IP address
func (rl *RateLimiter) LimitByIP(requestsPerMinute int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := security.GetClientIP(r)
			key := fmt.Sprintf("rate_limit:ip:%s", ip)

			allowed, err := rl.checkLimit(r.Context(), key, requestsPerMinute, time.Minute)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// LimitByUser rate limits requests by authenticated user
func (rl *RateLimiter) LimitByUser(requestsPerMinute int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserID(r.Context())
			if userID == "" {
				// Fall back to IP-based limiting
				ip := security.GetClientIP(r)
				userID = ip
			}

			key := fmt.Sprintf("rate_limit:user:%s", userID)

			allowed, err := rl.checkLimit(r.Context(), key, requestsPerMinute, time.Minute)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// LimitEndpoint rate limits specific endpoint
func (rl *RateLimiter) LimitEndpoint(endpoint string, requestsPerMinute int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := security.GetClientIP(r)
			key := fmt.Sprintf("rate_limit:endpoint:%s:%s", endpoint, ip)

			allowed, err := rl.checkLimit(r.Context(), key, requestsPerMinute, time.Minute)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (rl *RateLimiter) checkLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	// Increment counter
	count, err := rl.redis.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}

	// Set expiry on first request
	if count == 1 {
		rl.redis.Expire(ctx, key, window)
	}

	return count <= int64(limit), nil
}

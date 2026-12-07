package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/firatmio/auth-go/models"
	"github.com/firatmio/auth-go/utils"
)

func NewRateLimiter(limit int, window time.Duration) *models.RateLimiter {
	return &models.RateLimiter{
		Clients: make(map[string]*models.ClientInfo),
		Limit:   limit,
		Window:  window,
	}
}

func RateLimitMiddleware(rl *models.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := GetClientIP(r)

			if !rl.Allow(clientIP) {
				retryAfter := rl.RetryAfter(clientIP)

				seconds := int64((retryAfter + time.Second - 1) / time.Second)
				if seconds < 1 {
					seconds = 1
				}

				w.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
				utils.WriteError(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

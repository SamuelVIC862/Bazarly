package middleware

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	attempts map[string][]time.Time
	mu       sync.Mutex
	maxAttempts int
	windowSize  time.Duration
}

func NewRateLimiter(maxAttempts int, windowSize time.Duration) *RateLimiter {
	return &RateLimiter{
		attempts:    make(map[string][]time.Time),
		maxAttempts: maxAttempts,
		windowSize:  windowSize,
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.windowSize)

	// Remove old attempts outside the window
	if times, exists := rl.attempts[key]; exists {
		var valid []time.Time
		for _, t := range times {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		rl.attempts[key] = valid
	}

	// Check if limit exceeded
	if len(rl.attempts[key]) >= rl.maxAttempts {
		return false
	}

	// Record this attempt
	rl.attempts[key] = append(rl.attempts[key], now)
	return true
}

func RateLimitMiddleware(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := r.RemoteAddr
			if !limiter.Allow(clientIP) {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"error":"limite de requisições excedido"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

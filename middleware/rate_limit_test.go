package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter_AllowWithinLimit(t *testing.T) {
	limiter := NewRateLimiter(3, 1*time.Minute)

	for i := 0; i < 3; i++ {
		if !limiter.Allow("192.168.1.1") {
			t.Errorf("esperado permitir tentativa %d", i+1)
		}
	}
}

func TestRateLimiter_DenyAfterLimit(t *testing.T) {
	limiter := NewRateLimiter(2, 1*time.Minute)

	limiter.Allow("192.168.1.1")
	limiter.Allow("192.168.1.1")

	if limiter.Allow("192.168.1.1") {
		t.Error("esperado negar após limite")
	}
}

func TestRateLimiter_DifferentIPs(t *testing.T) {
	limiter := NewRateLimiter(1, 1*time.Minute)

	if !limiter.Allow("192.168.1.1") {
		t.Error("esperado permitir primeira tentativa IP1")
	}
	if !limiter.Allow("192.168.1.2") {
		t.Error("esperado permitir primeira tentativa IP2")
	}
}

func TestRateLimitMiddleware_AllowRequest(t *testing.T) {
	limiter := NewRateLimiter(2, 1*time.Minute)

	handler := RateLimitMiddleware(limiter)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestRateLimitMiddleware_DenyRequest(t *testing.T) {
	limiter := NewRateLimiter(1, 1*time.Minute)

	handler := RateLimitMiddleware(limiter)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Primeira requisição deve passar
	req1 := httptest.NewRequest("GET", "/", nil)
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("esperado 200 na primeira requisição, recebeu %d", w1.Code)
	}

	// Segunda requisição deve ser negada
	req2 := httptest.NewRequest("GET", "/", nil)
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("esperado 429, recebeu %d", w2.Code)
	}
}

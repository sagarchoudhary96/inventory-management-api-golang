package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRateLimitTestRouter(rl *RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(rl.Middleware())
	r.GET("/inventory", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.GET("/swagger/index.html", func(c *gin.Context) {
		c.String(http.StatusOK, "swagger")
	})
	return r
}

func TestRateLimiterBurstAndThrottle(t *testing.T) {
	rl := NewRateLimiter(1, 5)
	defer rl.Stop()

	r := setupRateLimitTestRouter(rl)

	// Burst of 5 requests from the same IP should succeed.
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/inventory", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code, "request %d within burst should succeed", i+1)
	}

	// 6th immediate request from the same IP should be rate limited.
	req := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	req.RemoteAddr = "192.0.2.10:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Equal(t, "1", w.Header().Get("Retry-After"))
	assert.Contains(t, w.Body.String(), "rate limit exceeded")

	// A different client IP has its own independent bucket.
	otherReq := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	otherReq.RemoteAddr = "192.0.2.99:54321"
	otherW := httptest.NewRecorder()
	r.ServeHTTP(otherW, otherReq)
	assert.Equal(t, http.StatusOK, otherW.Code)
}

func TestRateLimiterRefill(t *testing.T) {
	// 20 req/s (1 token every 50ms), burst of 1.
	rl := NewRateLimiter(20, 1)
	defer rl.Stop()

	r := setupRateLimitTestRouter(rl)

	req1 := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	req1.RemoteAddr = "198.51.100.1:1000"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusOK, w1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	req2.RemoteAddr = "198.51.100.1:1000"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusTooManyRequests, w2.Code)

	time.Sleep(70 * time.Millisecond)

	req3 := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	req3.RemoteAddr = "198.51.100.1:1000"
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusOK, w3.Code)
}

func TestRateLimiterExemptsSwagger(t *testing.T) {
	rl := NewRateLimiter(1, 1)
	defer rl.Stop()

	r := setupRateLimitTestRouter(rl)

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		req.RemoteAddr = "192.0.2.50:1111"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}
}

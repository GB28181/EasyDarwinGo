package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func BenchmarkHealthz(b *testing.B) {
	r := gin.New()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/healthz", nil)
		r.ServeHTTP(w, req)
	}
}

func BenchmarkRateLimiter(b *testing.B) {
	rl := newRateLimiter(1000000, time.Minute)
	ip := "192.168.1.1"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rl.allow(ip)
	}
}

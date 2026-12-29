package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTraceID(t *testing.T) {
	r := gin.New()
	r.Use(TraceID())
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"traceID": c.GetString("traceID")})
	})

	// Test auto-generated trace ID
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if w.Header().Get("X-Trace-ID") == "" {
		t.Error("X-Trace-ID header should be set")
	}

	// Test custom trace ID
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-Trace-ID", "custom-trace-123")
	r.ServeHTTP(w2, req2)
	if w2.Header().Get("X-Trace-ID") != "custom-trace-123" {
		t.Errorf("custom trace ID: got %s", w2.Header().Get("X-Trace-ID"))
	}
}

func TestRequireRole(t *testing.T) {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("github.com/EasyDarwin/sessions", &mockAdminSession{})
		c.Next()
	})
	r.Use(RequireRole("admin"))
	r.GET("/admin", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("admin should be allowed, got %d", w.Code)
	}
}

type mockAdminSession struct{ mockSession }

func (m *mockAdminSession) Get(key interface{}) interface{} {
	if key == "roles" {
		return []string{"admin"}
	}
	return m.mockSession.Get(key)
}

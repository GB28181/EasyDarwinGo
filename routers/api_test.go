package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/GB28181/EasyDarwin/cors"
	"github.com/GB28181/EasyDarwin/sessions"
	"github.com/gin-gonic/gin"
)

func TestLoginRequired(t *testing.T) {
	r := gin.New()
	// Mock session middleware that sets uid
	r.Use(func(c *gin.Context) {
		c.Set("github.com/EasyDarwin/sessions", &mockSession{})
		c.Next()
	})
	r.Use(NeedLogin())
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("expected 200 with mock session, got %d", w.Code)
	}
}

type mockSession struct{}

func (m *mockSession) Get(key interface{}) interface{} {
	if key == "uid" {
		return "admin"
	}
	return nil
}
func (m *mockSession) Set(key, val interface{})                    {}
func (m *mockSession) Delete(key interface{})                       {}
func (m *mockSession) Clear()                                       {}
func (m *mockSession) AddFlash(value interface{}, vars ...string)   {}
func (m *mockSession) Flashes(vars ...string) []interface{}         { return nil }
func (m *mockSession) Options(opts sessions.Options)                {}
func (m *mockSession) Save() error                                  { return nil }
func (m *mockSession) RenewID() (string, error)                     { return "", nil }
func (m *mockSession) ID() string                                   { return "mock" }
func (m *mockSession) SetMaxAge(maxAge int)                         {}
func (m *mockSession) Destroy()                                     {}

func TestRateLimitMultipleIPs(t *testing.T) {
	rl := newRateLimiter(2, time.Minute)
	ip1, ip2 := "10.0.0.1", "10.0.0.2"

	for i := 0; i < 2; i++ {
		if !rl.allow(ip1) {
			t.Errorf("ip1 request %d should be allowed", i+1)
		}
	}
	if rl.allow(ip1) {
		t.Error("ip1 request 3 should be denied")
	}

	if !rl.allow(ip2) {
		t.Error("ip2 should be allowed independently")
	}
}

func TestPageResponse(t *testing.T) {
	rows := []interface{}{
		map[string]interface{}{"id": 1, "name": "a"},
		map[string]interface{}{"id": 2, "name": "b"},
		map[string]interface{}{"id": 3, "name": "c"},
	}
	pr := NewPageResponse(rows)
	if pr.Total != 3 {
		t.Errorf("total: got %d, want 3", pr.Total)
	}

	pr2 := NewPageResponse(rows)
	pr2.Slice(0, 2)
	if len(pr2.Rows.([]interface{})) != 2 {
		t.Errorf("sliced rows: got %d, want 2", len(pr2.Rows.([]interface{})))
	}

	pr3 := NewPageResponse(rows)
	pr3.Sort("name", "desc")
	first := pr3.Rows.([]interface{})[0].(map[string]interface{})
	if first["name"] != "c" {
		t.Errorf("sorted first: got %v, want c", first["name"])
	}
}

func TestCORSConfig(t *testing.T) {
	cfg := cors.DefaultConfig()
	if !cfg.AllowOriginFunc("http://example.com") {
		t.Error("default should allow all origins")
	}
}

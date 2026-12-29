package rtsp

import (
	"testing"
)

func TestRedisUserProvider(t *testing.T) {
	p := NewRedisUserProvider()

	// Default admin should work (falls back to config)
	pwd, err := p.GetPassword("admin")
	if err != nil {
		t.Skipf("Redis not available or admin not found: %v", err)
	}
	if pwd == "" {
		t.Error("admin password should not be empty")
	}

	// Non-existent user should return error
	_, err = p.GetPassword("nonexistent-user-xyz")
	if err == nil {
		t.Error("expected error for non-existent user")
	}
}

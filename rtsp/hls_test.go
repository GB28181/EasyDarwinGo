package rtsp

import (
	"testing"
	"time"
)

func TestHLSStream(t *testing.T) {
	stream := &HLSStream{
		Path:   "/live/test",
		Config: DefaultHLSConfig(),
	}

	// Test playlist generation
	playlist := stream.Playlist()
	if playlist == "" {
		t.Error("playlist should not be empty")
	}
	if !containsStr(playlist, "#EXTM3U") {
		t.Error("playlist should contain #EXTM3U")
	}
	if !containsStr(playlist, "#EXT-X-TARGETDURATION:6") {
		t.Error("playlist should contain target duration 6")
	}

	// Test segment URL
	url := stream.SegmentURL(0)
	if url != "/hls//live/test/segment_0.ts" {
		t.Errorf("segment URL: got %s", url)
	}
}

func TestHLSConfig(t *testing.T) {
	cfg := DefaultHLSConfig()
	if cfg.SegmentDuration != 6*time.Second {
		t.Errorf("segment duration: got %v", cfg.SegmentDuration)
	}
	if cfg.WindowSize != 5 {
		t.Errorf("window size: got %d", cfg.WindowSize)
	}
}

func TestStreamHealth(t *testing.T) {
	// Update health
	UpdateStreamHealth("/live/test", true)

	// Check health — should be healthy (just updated)
	alerts := CheckStreamHealth(1 * time.Second)
	if len(alerts) > 0 {
		t.Error("should not alert for recently active stream")
	}

	// Simulate timeout
	h := streamHealthMap["/live/test"]
	h.LastActive = time.Now().Add(-2 * time.Second)

	alerts = CheckStreamHealth(1 * time.Second)
	if len(alerts) == 0 {
		t.Error("should alert for timed-out stream")
	}
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

package rtsp

import (
	"time"
)

// StreamHealth tracks the health status of a stream.
type StreamHealth struct {
	Path        string
	LastActive  time.Time
	Connected   bool
	AlertSent   bool
}

var streamHealthMap = make(map[string]*StreamHealth)

// UpdateStreamHealth updates the health status of a stream.
func UpdateStreamHealth(path string, connected bool) {
	h, ok := streamHealthMap[path]
	if !ok {
		h = &StreamHealth{Path: path}
		streamHealthMap[path] = h
	}
	h.LastActive = time.Now()
	h.Connected = connected
	h.AlertSent = false
}

// CheckStreamHealth checks for streams that have been inactive for too long.
// Returns a list of streams that need attention.
func CheckStreamHealth(timeout time.Duration) []StreamHealth {
	now := time.Now()
	var alerts []StreamHealth
	for _, h := range streamHealthMap {
		if h.Connected && now.Sub(h.LastActive) > timeout && !h.AlertSent {
			h.AlertSent = true
			alerts = append(alerts, *h)
		}
	}
	return alerts
}

package routers

import (
	"time"

	"github.com/GB28181/EasyDarwin/rtsp"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/websocket"
)

// StreamStatus represents the current status of a stream.
type StreamStatus struct {
	Path      string    `json:"path"`
	Online    bool      `json:"online"`
	PlayerCnt int       `json:"playerCnt"`
	Timestamp time.Time `json:"timestamp"`
}

// StreamWS handles WebSocket connections for real-time stream status updates.
func (h *APIHandler) StreamWS(c *gin.Context) {
	websocket.Handler(func(ws *websocket.Conn) {
		defer ws.Close()

		// Send initial status
		status := getStreamStatus()
		if err := websocket.JSON.Send(ws, status); err != nil {
			return
		}

		// Periodic updates every 2 seconds
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			status := getStreamStatus()
			if err := websocket.JSON.Send(ws, status); err != nil {
				return
			}
		}
	}).ServeHTTP(c.Writer, c.Request)
}

func getStreamStatus() []StreamStatus {
	var result []StreamStatus
	for it := rtsp.Instance.GetPushers().Iterator(); !it.Done(); {
		_, _pusher := it.Next()
		pusher := _pusher.(rtsp.Pusher)
		result = append(result, StreamStatus{
			Path:      pusher.Path(),
			Online:    true,
			PlayerCnt: pusher.GetPlayers().Len(),
			Timestamp: time.Now(),
		})
	}
	return result
}

package routers

import (
	"net/http"

	"github.com/GB28181/EasyDarwin/rtsp"
	"github.com/gin-gonic/gin"
)

// HLSPlaylist serves the M3U8 playlist for a stream.
func (h *APIHandler) HLSPlaylist(c *gin.Context) {
	path := c.Param("path")
	if path == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "path required"})
		return
	}

	pusher := rtsp.Instance.GetPusher(path, nil)
	if pusher == nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "stream not found"})
		return
	}

	stream := rtsp.NewHLSStream(pusher)
	c.Header("Content-Type", "application/vnd.apple.mpegurl")
	c.String(http.StatusOK, stream.Playlist())
}

// FLVStream serves an HTTP-FLV stream.
func (h *APIHandler) FLVStream(c *gin.Context) {
	path := c.Param("path")
	if path == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "path required"})
		return
	}

	pusher := rtsp.Instance.GetPusher(path, nil)
	if pusher == nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "stream not found"})
		return
	}

	// HTTP-FLV streaming requires a full FLV muxer implementation.
	// For now, return a redirect to the RTSP URL.
	c.Header("Content-Type", "video/x-flv")
	c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
		"error": "FLV streaming not yet implemented",
		"rtsp":  pusher.Source(),
	})
}

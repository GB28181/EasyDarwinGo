package rtsp

import (
	"fmt"
	"time"
)

// HLSConfig holds HLS streaming configuration.
type HLSConfig struct {
	SegmentDuration time.Duration // TS segment duration (default 6s)
	WindowSize      int           // Number of segments in playlist (default 5)
}

// DefaultHLSConfig returns the default HLS configuration.
func DefaultHLSConfig() HLSConfig {
	return HLSConfig{
		SegmentDuration: 6 * time.Second,
		WindowSize:      5,
	}
}

// HLSStream represents an HLS stream endpoint.
type HLSStream struct {
	Path   string
	Config HLSConfig
	// Segments are generated on-demand from the RTSP stream
}

// NewHLSStream creates a new HLS stream from an RTSP pusher.
func NewHLSStream(pusher Pusher) *HLSStream {
	return &HLSStream{
		Path:   pusher.Path(),
		Config: DefaultHLSConfig(),
	}
}

// Playlist generates the M3U8 playlist for the stream.
func (s *HLSStream) Playlist() string {
	return fmt.Sprintf(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:%d
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-PLAYLIST-TYPE:EVENT
`, int(s.Config.SegmentDuration.Seconds()))
}

// SegmentURL returns the URL for a TS segment.
func (s *HLSStream) SegmentURL(index int) string {
	return fmt.Sprintf("/hls/%s/segment_%d.ts", s.Path, index)
}

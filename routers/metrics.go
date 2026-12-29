package routers

import (
	"fmt"
	"net/http"

	"github.com/GB28181/EasyDarwin/rtsp"
	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// Metrics exposes Prometheus-compatible metrics.
func (h *APIHandler) Metrics(c *gin.Context) {
	m, _ := mem.VirtualMemory()
	cpuPct, _ := cpu.Percent(0, false)

	var pusherCount int
	var playerCount int
	for it := rtsp.Instance.GetPushers().Iterator(); !it.Done(); {
		_, _pusher := it.Next()
		pusher := _pusher.(rtsp.Pusher)
		pusherCount++
		playerCount += pusher.GetPlayers().Len()
	}

	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	body := fmt.Sprintf(`# HELP easydarwin_cpu_percent CPU usage percentage
# TYPE easydarwin_cpu_percent gauge
easydarwin_cpu_percent %.2f
# HELP easydarwin_mem_used_bytes Memory used in bytes
# TYPE easydarwin_mem_used_bytes gauge
easydarwin_mem_used_bytes %d
# HELP easydarwin_mem_total_bytes Memory total in bytes
# TYPE easydarwin_mem_total_bytes gauge
easydarwin_mem_total_bytes %d
# HELP easydarwin_pushers Number of active pushers
# TYPE easydarwin_pushers gauge
easydarwin_pushers %d
# HELP easydarwin_players Number of active players
# TYPE easydarwin_players gauge
easydarwin_players %d
`,
		cpuPct[0]*100, m.Used, m.Total, pusherCount, playerCount)

	c.String(http.StatusOK, body)
}

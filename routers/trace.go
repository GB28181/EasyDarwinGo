package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TraceID middleware adds a unique trace ID to each request.
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = uuid.New().String()
		}
		c.Set("traceID", traceID)
		c.Header("X-Trace-ID", traceID)
		c.Next()
	}
}

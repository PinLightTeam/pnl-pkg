package utils

import "github.com/gin-gonic/gin"

func GetTraceID(c *gin.Context) string {
	if traceID, ok := c.Get("traceID"); ok {
		return traceID.(string)
	}
	return ""
}

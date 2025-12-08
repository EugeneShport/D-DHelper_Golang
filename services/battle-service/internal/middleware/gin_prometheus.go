package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"strconv"
)

func GinPrometheus() gin.HandlerFunc {
	return func(c *gin.Context) {
		timer := prometheus.NewTimer(HTTPDuration.WithLabelValues(c.FullPath(), c.Request.Method))
		defer timer.ObserveDuration()

		HTTPRequests.WithLabelValues(c.FullPath(), c.Request.Method, "").Inc()

		c.Next()

		status := strconv.Itoa(c.Writer.Status())
		HTTPRequests.WithLabelValues(c.FullPath(), c.Request.Method, status).Inc()
	}
}

package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"strconv"
)

var (
	HTTPDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "Duration"},
		[]string{"path", "method"},
	)
	HTTPRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "http_requests_total", Help: "Total requests"},
		[]string{"path", "method", "status"},
	)
)

func init() {
	prometheus.MustRegister(HTTPDuration, HTTPRequests)
}

func GinPrometheus() gin.HandlerFunc {
	return func(c *gin.Context) {
		timer := prometheus.NewTimer(HTTPDuration.WithLabelValues(c.FullPath(), c.Request.Method))
		defer timer.ObserveDuration()

		c.Next()

		status := strconv.Itoa(c.Writer.Status())
		HTTPRequests.WithLabelValues(c.FullPath(), c.Request.Method, status).Inc()
	}
}

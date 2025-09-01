package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ritikaxg/prometheus-golang/internal/metrics"
)

/*
strconv.Itoa(...)

strconv is Go’s package for string ↔ number conversions.

Itoa = Int to ASCII (convert integer to string).

Takes an int, returns a string.
*/

func MetricsMiddleware() gin.HandlerFunc { // fn that returns another fn
	return func(c *gin.Context) {
		start := time.Now()
		metrics.ActiveRequests.Inc()

		// Process request
		c.Next()

		durationMs := float64(time.Since(start).Milliseconds())
		statusCode := strconv.Itoa(c.Writer.Status()) // c.Writer : HTTP Response Writer

		// Update metrics
		metrics.ActiveRequests.Dec()
		metrics.RequestCount.WithLabelValues(c.Request.Method, c.FullPath(), statusCode).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(c.Request.Method, c.FullPath(), statusCode).Observe(durationMs)
	}
}

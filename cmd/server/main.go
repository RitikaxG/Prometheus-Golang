package main

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/ritikaxg/prometheus-golang/internal/metrics"
	"github.com/ritikaxg/prometheus-golang/internal/middleware"
	"github.com/ritikaxg/prometheus-golang/routes"
)

func main() {
	r := gin.Default()

	// Initialise metrics
	metrics.RegisterMetrics()

	// Attach Middleware
	r.Use(middleware.MetricsMiddleware())

	// Register Routes
	routes.RegisterRouter(r)

	// Expose metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	r.Run(":8080")

}

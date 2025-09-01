package metrics

/*
prometheus.NewCounterVec, prometheus.NewGauge, prometheus.NewHistogramVec, etc.
- These create metrics manually. You must register them yourself with prometheus.MustRegister(metric) before they can be exposed.

promauto.NewCounter, promauto.NewGauge, promauto.NewHistogram, etc.
- These are the auto-registering versions. When you use promauto, the metric is automatically registered with Prometheus’s default registry.
So you don’t need to call MustRegister.

*/

import "github.com/prometheus/client_golang/prometheus"

// Short variable declarations requestCount := .. is only allowed inside function, so it won't work here you have to declare them as global variables using var
var (
	// U use Vec when u need to attach labels
	RequestCount = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "total_http_requests",
		Help: "Total no of HTTP Requests",
	},
		// Go slices ( dynamic arrays that defines labels u want in ur metrics )
		[]string{"method", "route", "status_code"},
	)

	ActiveRequests = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "active_requests",
		Help: "No of active requests",
	})

	HTTPRequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_ms",
		Help:    "Duration of http requests in millisecond",
		Buckets: []float64{50, 100, 300, 500, 1000, 2000, 3000, 5000},
	},
		[]string{"method", "route", "status_code"},
	)
)

// Register all Metrics
func RegisterMetrics() {
	prometheus.MustRegister(HTTPRequestDuration, ActiveRequests, RequestCount)
}

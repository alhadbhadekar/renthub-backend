package observability

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	// ✅ Total HTTP requests by route + method + status
	// rental_api_http_requests_total{method, path, status}
	HttpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "rental",
			Subsystem: "api",
			Name:      "http_requests_total",
			Help:      "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// ✅ Request latency histogram (P50 / P90 / P99 in Grafana)
	// rental_api_http_request_duration_seconds_bucket{method, path, le}
	HttpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "rental",
			Subsystem: "api",
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request latency",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// ✅ Admin auth failures
	// rental_security_admin_auth_failures_total{reason}
	AdminAuthFailures = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "rental",
			Subsystem: "security",
			Name:      "admin_auth_failures_total",
			Help:      "Total number of failed admin authentications",
		},
		[]string{"reason"},
	)
)

// ✅ Register all metrics at startup
func InitMetrics() {
	prometheus.MustRegister(
		HttpRequestsTotal,
		HttpRequestDuration,
		AdminAuthFailures,
	)
}

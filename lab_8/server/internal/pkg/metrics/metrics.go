package metrics

import (
	"fmt"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	once sync.Once

	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "invent",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests processed.",
		},
		[]string{"method", "route", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "invent",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request latency in seconds.",
			// Разумные диапазоны для типичных REST API.
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "route", "status"},
	)

	httpErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "invent",
			Subsystem: "http",
			Name:      "errors_total",
			Help:      "Total number of HTTP error responses (4xx, 5xx).",
		},
		[]string{"method", "route", "code_class"},
	)

	authTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "invent",
			Subsystem: "auth",
			Name:      "total",
			Help:      "Total number of authentication attempts.",
		},
		[]string{"status"},
	)
)

func Register() {
	once.Do(func() {
		prometheus.MustRegister(httpRequestsTotal)
		prometheus.MustRegister(httpRequestDuration)
		prometheus.MustRegister(httpErrorsTotal)
		prometheus.MustRegister(authTotal)
	})
}

func IncAuthStatus(status int) {
	Register()
	authTotal.WithLabelValues(fmt.Sprintf("%d", status)).Inc()
}

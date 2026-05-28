package datacache

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	metricsOnce sync.Once

	opsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "invent",
			Subsystem: "cache",
			Name:      "operations_total",
			Help:      "Data cache operations by resource and result.",
		},
		[]string{"resource", "result"},
	)
)

func registerMetrics() {
	metricsOnce.Do(func() {
		prometheus.MustRegister(opsTotal)
	})
}

func incMetric(resource string, result Result) {
	registerMetrics()
	opsTotal.WithLabelValues(resource, string(result)).Inc()
}

// ResourceFromKey извлекает логическое имя ресурса из ключа (types, locations, …).
func ResourceFromKey(key string) string {
	k := stringsTrimPrefix(key, prefix)
	if k == "" {
		return "unknown"
	}
	if i := indexByte(k, ':'); i >= 0 {
		return k[:i]
	}
	return k
}

func stringsTrimPrefix(s, p string) string {
	if len(s) >= len(p) && s[:len(p)] == p {
		return s[len(p):]
	}
	return s
}

func indexByte(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func observe(resource string, result Result) {
	if resource == "" {
		resource = "unknown"
	}
	incMetric(resource, result)
}

// ObserveKey — метрика по полному ключу кэша.
func ObserveKey(key string, result Result) {
	observe(ResourceFromKey(key), result)
}

// ObserveResource — метрика по имени ресурса.
func ObserveResource(resource string, result Result) {
	observe(resource, result)
}

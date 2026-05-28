package metrics

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func statusClass(code int) string {
	switch {
	case code >= 500:
		return "5xx"
	case code >= 400:
		return "4xx"
	case code >= 300:
		return "3xx"
	case code >= 200:
		return "2xx"
	default:
		return "1xx"
	}
}

// GinMetrics собирает Prometheus метрики на запрос.
// Labels используют gin's FullPath() (шаблон маршрута) для избежания высокой кардинальности.
func GinMetrics() gin.HandlerFunc {
	Register()
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()

		route := ctx.FullPath()
		if route == "" {
			route = ctx.Request.URL.Path // fallback (например, 404 до сопоставления маршрута)
		}

		// Не считаем метрики для эндпойнта выдачи самих метрик
		if route == "/metrics" || ctx.Request.URL.Path == "/metrics" {
			return
		}

		status := ctx.Writer.Status()
		statusStr := fmt.Sprintf("%d", status)

		dur := time.Since(start).Seconds()

		httpRequestsTotal.WithLabelValues(ctx.Request.Method, route, statusStr).Inc()
		httpRequestDuration.WithLabelValues(ctx.Request.Method, route, statusStr).Observe(dur)

		if status >= 400 {
			httpErrorsTotal.WithLabelValues(ctx.Request.Method, route, statusClass(status)).Inc()
		}
	}
}

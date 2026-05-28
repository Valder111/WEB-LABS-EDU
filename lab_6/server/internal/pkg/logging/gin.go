package logging

import (
	"time"

	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// GinLogger пишет одну структурированную запись логирования на запрос.
// Поля включают: метод, путь, статус, результат, задержку в миллисекундах.
func GinLogger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		path := ctx.Request.URL.Path
		// Пропускаем логирование запросов на /metrics
		skipLog := path == "/metrics"
		rawQuery := ctx.Request.URL.RawQuery
		if rawQuery != "" {
			path = path + "?" + rawQuery
		}

		ctx.Next()

		if skipLog {
			return
		}

		latency := time.Since(start)
		status := ctx.Writer.Status()

		entry := logrus.WithFields(logrus.Fields{
			"http_method": ctx.Request.Method,
			"path":        path,
			"status":      status,
			"latency_ms":  float64(latency) / float64(time.Millisecond),
			"client_ip":   ctx.ClientIP(),
		})

		if a := actor.Get(ctx); a != nil && a.ID != 0 {
			entry = entry.WithFields(logrus.Fields{
				"actor_id":   a.ID,
				"actor_role": a.Role,
			})
		}

		// Выбираем уровень логирования на основе класса статуса
		switch {
		case status >= 500:
			entry.Error("http_request")
		case status >= 400:
			entry.Warn("http_request")
		default:
			entry.Info("http_request")
		}
	}
}

package logging

import (
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

// Init настраивает глобальный логгер logrus, используемый по всему серверу.
// В продукционных (или подобных) окружениях уровень логирования устанавливается не ниже INFO.
func Init() {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	levelRaw := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	if levelRaw == "" {
		levelRaw = "info"
	}

	lvl, err := logrus.ParseLevel(levelRaw)
	if err != nil {
		lvl = logrus.InfoLevel
	}

	// production: не ниже INFO
	if env == "prod" || env == "production" {
		if lvl < logrus.InfoLevel {
			lvl = logrus.InfoLevel
		}
	}

	formatRaw := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_FORMAT")))
	if formatRaw == "" {
		// production - json (удобно для сбора/агрегации)
		// dev/local - text (читабельно в консоли)
		if env == "prod" || env == "production" {
			formatRaw = "json"
		} else {
			formatRaw = "text"
		}
	}

	logrus.SetLevel(lvl)
	switch formatRaw {
	case "text", "console", "pretty":
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	default:
		logrus.SetFormatter(&logrus.JSONFormatter{
			// RFC3339 — стандарт для машинного анализа и для людей.
			TimestampFormat: "2006-01-02T15:04:05Z07:00",
		})
	}
}

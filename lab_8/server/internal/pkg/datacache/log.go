package datacache

import (
	"github.com/sirupsen/logrus"
)

// Result — результат операции с кэшем (для логов и meta).
type Result string

const (
	ResultHit        Result = "hit"
	ResultMiss       Result = "miss"
	ResultSet        Result = "set"
	ResultInvalidate Result = "invalidate"
	ResultError      Result = "error"
)

func logEvent(key string, result Result, err error) {
	fields := logrus.Fields{
		"cache_key":    key,
		"cache_result": string(result),
	}
	entry := logrus.WithFields(fields)
	switch result {
	case ResultError:
		if err != nil {
			entry.WithError(err).Error("cache")
		} else {
			entry.Error("cache")
		}
	case ResultHit, ResultMiss:
		entry.Info("cache")
	default:
		entry.Info("cache")
	}
}

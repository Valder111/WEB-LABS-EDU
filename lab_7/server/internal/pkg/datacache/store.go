package datacache

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"time"

	"invent-web-app/internal/pkg/session"

	"github.com/redis/go-redis/v9"
)

// Enabled — можно отключить кэш данных (CACHE_DATA_ENABLED=false).
func Enabled() bool {
	v := os.Getenv("CACHE_DATA_ENABLED")
	if v == "" {
		return true
	}
	switch v {
	case "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

func ttlFor(resource string) time.Duration {
	envKey := "CACHE_" + resource + "_TTL_SECONDS"
	if v := os.Getenv(envKey); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	switch resource {
	case "types", "locations":
		return 10 * time.Minute
	case "models":
		return 5 * time.Minute
	case "equipment":
		return 2 * time.Minute
	case "report":
		return 3 * time.Minute
	default:
		return 5 * time.Minute
	}
}

// TTLTypes — TTL списка категорий.
func TTLTypes() time.Duration { return ttlFor("types") }

// TTLLocations — TTL списка локаций.
func TTLLocations() time.Duration { return ttlFor("locations") }

// TTLModels — TTL списка моделей.
func TTLModels() time.Duration { return ttlFor("models") }

// TTLEquipment — TTL списка экземпляров.
func TTLEquipment() time.Duration { return ttlFor("equipment") }

// TTLReport — TTL отчёта equipment-status.
func TTLReport() time.Duration { return ttlFor("report") }

// GetJSON читает JSON из Redis. ok=false при miss или отключённом кэше.
func GetJSON(ctx context.Context, key string, dest any) (ok bool, err error) {
	if !Enabled() {
		return false, nil
	}
	cli, err := session.Client()
	if err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return false, err
	}
	raw, err := cli.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		logEvent(key, ResultMiss, nil)
		ObserveKey(key, ResultMiss)
		return false, nil
	}
	if err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return false, err
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return false, err
	}
	logEvent(key, ResultHit, nil)
	ObserveKey(key, ResultHit)
	return true, nil
}

// SetJSON сохраняет JSON в Redis с TTL.
func SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	if !Enabled() {
		return nil
	}
	cli, err := session.Client()
	if err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return err
	}
	if err := cli.Set(ctx, key, raw, ttl).Err(); err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return err
	}
	logEvent(key, ResultSet, nil)
	ObserveKey(key, ResultSet)
	return nil
}

// Delete удаляет один ключ.
func Delete(ctx context.Context, key string) error {
	if !Enabled() {
		return nil
	}
	cli, err := session.Client()
	if err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return err
	}
	if err := cli.Del(ctx, key).Err(); err != nil {
		logEvent(key, ResultError, err)
		ObserveKey(key, ResultError)
		return err
	}
	logEvent(key, ResultInvalidate, nil)
	ObserveKey(key, ResultInvalidate)
	return nil
}

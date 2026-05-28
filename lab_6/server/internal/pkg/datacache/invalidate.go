package datacache

import (
	"context"

	"invent-web-app/internal/pkg/session"

	"github.com/sirupsen/logrus"
)

// DeletePattern удаляет все ключи по шаблону SCAN (например data:equipment:*).
func DeletePattern(ctx context.Context, pattern string) error {
	if !Enabled() {
		return nil
	}
	cli, err := session.Client()
	if err != nil {
		logEvent(pattern, ResultError, err)
		ObserveResource(ResourceFromKey(pattern), ResultError)
		return err
	}
	var cursor uint64
	var deleted int
	for {
		keys, next, err := cli.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			logEvent(pattern, ResultError, err)
			ObserveResource(ResourceFromKey(pattern), ResultError)
			return err
		}
		if len(keys) > 0 {
			if err := cli.Del(ctx, keys...).Err(); err != nil {
				logEvent(pattern, ResultError, err)
				ObserveResource(ResourceFromKey(pattern), ResultError)
				return err
			}
			deleted += len(keys)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	logrus.WithFields(logrus.Fields{
		"cache_key":     pattern,
		"cache_result":  string(ResultInvalidate),
		"deleted_count": deleted,
	}).Info("cache")
	ObserveResource(ResourceFromKey(pattern), ResultInvalidate)
	return nil
}

// InvalidateTypes — после CRUD категорий.
func InvalidateTypes(ctx context.Context) {
	_ = DeletePattern(ctx, PatternTypes())
}

// InvalidateLocations — после CRUD локаций.
func InvalidateLocations(ctx context.Context) {
	_ = DeletePattern(ctx, PatternLocations())
}

// InvalidateModels — после CRUD моделей.
func InvalidateModels(ctx context.Context) {
	_ = DeletePattern(ctx, PatternModels())
}

// InvalidateEquipment — после изменений экземпляров / связанных сущностей.
func InvalidateEquipment(ctx context.Context) {
	_ = DeletePattern(ctx, PatternEquipment())
	InvalidateReports(ctx)
}

// InvalidateReports — после изменений, влияющих на агрегаты.
func InvalidateReports(ctx context.Context) {
	_ = DeletePattern(ctx, PatternReports())
}

// InvalidateCatalog — types + models (при изменении иерархии).
func InvalidateCatalog(ctx context.Context) {
	InvalidateTypes(ctx)
	InvalidateModels(ctx)
}

// InvalidateAllEquipmentDomain — полная инвалидация каталога и экземпляров.
func InvalidateAllEquipmentDomain(ctx context.Context) {
	InvalidateCatalog(ctx)
	InvalidateLocations(ctx)
	InvalidateEquipment(ctx)
}

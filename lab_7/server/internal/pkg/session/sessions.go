package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func key(jti string) string {
	return fmt.Sprintf("session:%s", jti)
}

func Put(ctx context.Context, jti string, userID uint, ttl time.Duration) error {
	c, err := Client()
	if err != nil {
		return err
	}
	return c.Set(ctx, key(jti), fmt.Sprintf("%d", userID), ttl).Err()
}

func GetUserID(ctx context.Context, jti string) (string, bool, error) {
	c, err := Client()
	if err != nil {
		return "", false, err
	}
	v, err := c.Get(ctx, key(jti)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", false, nil
		}
		return "", false, err
	}
	return v, true, nil
}

func Delete(ctx context.Context, jti string) error {
	c, err := Client()
	if err != nil {
		return err
	}
	return c.Del(ctx, key(jti)).Err()
}

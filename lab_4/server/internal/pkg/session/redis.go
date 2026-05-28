package session

import (
	"context"
	"errors"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	once    sync.Once
	client  *redis.Client
	initErr error
)

func redisAddr() string {
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		return v
	}
	return "localhost:6379"
}

func redisDB() int {
	v := os.Getenv("REDIS_DB")
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func Client() (*redis.Client, error) {
	once.Do(func() {
		client = redis.NewClient(&redis.Options{
			Addr: redisAddr(),
			DB:   redisDB(),
		})
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := client.Ping(ctx).Err(); err != nil {
			initErr = err
		}
	})
	if initErr != nil {
		return nil, initErr
	}
	if client == nil {
		return nil, errors.New("redis client init failed")
	}
	return client, nil
}

func TTL() time.Duration {
	// секунды. Дефолт 0 = без истечения срока действия
	v := os.Getenv("SESSION_TTL_SECONDS")
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

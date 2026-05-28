package storage

import (
	"context"
	"io"
	"time"
)

type Storage interface {
	Upload(ctx context.Context, key string, file io.Reader, size int64, contentType string) error
	GetURL(key string) string
	GetPresignedURL(ctx context.Context, key string, expires time.Duration) (string, error)
}

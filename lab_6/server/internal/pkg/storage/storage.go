package storage

import (
	"context"
	"io"
	"time"
)

// ListedObject — метаданные объекта при листинге бакета.
type ListedObject struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ContentType  string    `json:"content_type,omitempty"`
}

type Storage interface {
	Upload(ctx context.Context, key string, file io.Reader, size int64, contentType string) error
	Remove(ctx context.Context, key string) error
	ListObjects(ctx context.Context, prefix string, recursive bool, maxKeys int, startAfter string) ([]ListedObject, string, error)
	GetURL(key string) string
	GetPresignedURL(ctx context.Context, key string, expires time.Duration) (string, error)
}

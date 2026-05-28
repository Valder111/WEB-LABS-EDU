package repository

import (
	"context"
	"io"
	"path"
	"strings"
	"time"

	"invent-web-app/internal/pkg/storage"

	"github.com/google/uuid"
)

func (r *Repository) StorageUpload(ctx context.Context, key string, rdr io.Reader, size int64, contentType string) error {
	if r.Storage == nil {
		return errStorageNotConfigured()
	}
	return r.Storage.Upload(ctx, key, rdr, size, contentType)
}

func (r *Repository) StoragePresign(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if r.Storage == nil {
		return "", errStorageNotConfigured()
	}
	return r.Storage.GetPresignedURL(ctx, key, ttl)
}

func (r *Repository) StorageRemove(ctx context.Context, key string) error {
	if r.Storage == nil {
		return nil
	}
	return r.Storage.Remove(ctx, strings.TrimLeft(key, "/"))
}

func (r *Repository) StorageListObjects(ctx context.Context, prefix string, recursive bool, maxKeys int, startAfter string) ([]storage.ListedObject, string, error) {
	if r.Storage == nil {
		return nil, "", errStorageNotConfigured()
	}
	return r.Storage.ListObjects(ctx, strings.TrimLeft(prefix, "/"), recursive, maxKeys, strings.TrimLeft(startAfter, "/"))
}

func (r *Repository) StorageBuildUploadKey(prefix, originalFilename string) string {
	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		prefix = "uploads"
	}
	ext := strings.ToLower(path.Ext(originalFilename))
	if len(ext) > 16 {
		ext = ""
	}
	return path.Join(prefix, uuid.NewString()+ext)
}

func errStorageNotConfigured() error {
	return &storageConfigError{msg: "storage not configured"}
}

type storageConfigError struct{ msg string }

func (e *storageConfigError) Error() string { return e.msg }

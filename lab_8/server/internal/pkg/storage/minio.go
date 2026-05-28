package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioConfig struct {
	Endpoint       string // host:port for S3 API (e.g. localhost:9000 or minio:9000)
	AccessKey      string
	SecretKey      string
	Bucket         string
	UseSSL         bool
	PublicEndpoint string // optional: external/public host:port (e.g. localhost:9000)
}

type MinioStorage struct {
	client *minio.Client
	cfg    MinioConfig
}

func NewMinioStorage(cfg MinioConfig) (*MinioStorage, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("minio endpoint is empty")
	}
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("minio bucket is empty")
	}

	cl, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, err
	}

	return &MinioStorage{client: cl, cfg: cfg}, nil
}

func (s *MinioStorage) Upload(ctx context.Context, key string, file io.Reader, size int64, contentType string) error {
	key = strings.TrimLeft(key, "/")
	if key == "" {
		return fmt.Errorf("empty object key")
	}

	_, err := s.client.PutObject(ctx, s.cfg.Bucket, key, file, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (s *MinioStorage) Remove(ctx context.Context, key string) error {
	key = strings.TrimLeft(key, "/")
	if key == "" {
		return fmt.Errorf("empty object key")
	}
	return s.client.RemoveObject(ctx, s.cfg.Bucket, key, minio.RemoveObjectOptions{})
}

func (s *MinioStorage) ListObjects(ctx context.Context, prefix string, recursive bool, maxKeys int, startAfter string) ([]ListedObject, string, error) {
	prefix = strings.TrimLeft(prefix, "/")
	startAfter = strings.TrimLeft(startAfter, "/")
	if maxKeys <= 0 {
		maxKeys = 50
	}
	if maxKeys > 500 {
		maxKeys = 500
	}
	opts := minio.ListObjectsOptions{
		Prefix:       prefix,
		Recursive:    recursive,
		WithMetadata: true,
		StartAfter:   startAfter,
	}
	out := make([]ListedObject, 0, maxKeys)
	var lastKey string
	for obj := range s.client.ListObjects(ctx, s.cfg.Bucket, opts) {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		if obj.Err != nil {
			return nil, "", obj.Err
		}
		if obj.Key == "" {
			continue
		}
		out = append(out, ListedObject{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			ContentType:  obj.ContentType,
		})
		lastKey = obj.Key
		if len(out) >= maxKeys {
			break
		}
	}
	next := ""
	if len(out) >= maxKeys && lastKey != "" {
		next = lastKey
	}
	return out, next, nil
}

func (s *MinioStorage) GetURL(key string) string {
	key = strings.TrimLeft(key, "/")
	host := strings.TrimSpace(s.cfg.PublicEndpoint)
	if host == "" {
		host = s.cfg.Endpoint
	}

	scheme := "http"
	if s.cfg.UseSSL {
		scheme = "https"
	}

	u := url.URL{
		Scheme: scheme,
		Host:   host,
		Path:   "/" + s.cfg.Bucket + "/" + key,
	}
	return u.String()
}

func (s *MinioStorage) GetPresignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	key = strings.TrimLeft(key, "/")
	reqParams := make(url.Values)

	u, err := s.client.PresignedGetObject(ctx, s.cfg.Bucket, key, expires, reqParams)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

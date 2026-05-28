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

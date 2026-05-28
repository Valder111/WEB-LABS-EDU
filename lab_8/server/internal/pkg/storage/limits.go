package storage

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultMaxImageBytes    int64 = 4 * 1024 * 1024  // 4 MiB
	defaultMaxDocumentBytes int64 = 10 * 1024 * 1024 // 10 MiB
)

// UploadLimits — лимиты размера загружаемых объектов в MinIO (проверка на сервере).
type UploadLimits struct {
	MaxImageBytes    int64
	MaxDocumentBytes int64
}

func UploadLimitsFromEnv() UploadLimits {
	return UploadLimits{
		MaxImageBytes:    envBytes("MINIO_MAX_IMAGE_BYTES", defaultMaxImageBytes),
		MaxDocumentBytes: envBytes("MINIO_MAX_DOCUMENT_BYTES", defaultMaxDocumentBytes),
	}
}

func envBytes(name string, fallback int64) int64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func prefixRoot(prefix string) string {
	p := strings.Trim(strings.ToLower(strings.Trim(prefix, "/")), "/")
	if p == "" {
		return ""
	}
	if i := strings.Index(p, "/"); i >= 0 {
		return p[:i]
	}
	return p
}

func isImageContentType(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "image/")
}

// MaxBytesForUpload возвращает допустимый размер для prefix и MIME-типа.
func (l UploadLimits) MaxBytesForUpload(prefix, contentType string) int64 {
	switch prefixRoot(prefix) {
	case "docs":
		return l.MaxDocumentBytes
	case "users", "equipment", "models", "types":
		return l.MaxImageBytes
	default:
		if isImageContentType(contentType) {
			return l.MaxImageBytes
		}
		return l.MaxDocumentBytes
	}
}

func (l UploadLimits) ValidateUpload(prefix, contentType string, size int64) error {
	if size < 0 {
		return fmt.Errorf("negative file size")
	}
	max := l.MaxBytesForUpload(prefix, contentType)
	if size > max {
		return &uploadTooLargeError{max: max}
	}
	return nil
}

type uploadTooLargeError struct {
	max int64
}

func (e *uploadTooLargeError) Error() string {
	return fmt.Sprintf("file exceeds limit (%s)", formatBytes(e.max))
}

func (e *uploadTooLargeError) MaxBytes() int64 { return e.max }

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d Б", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	units := []string{"КБ", "МБ", "ГБ", "ТБ"}
	if exp >= len(units) {
		exp = len(units) - 1
	}
	return fmt.Sprintf("%.2f %s", float64(n)/float64(div), units[exp])
}

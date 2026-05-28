package repository

import (
	"path"
	"strconv"
	"strings"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// FileUpload
// @Summary Загрузить файл в хранилище (MinIO)
// @Tags Files
// @Security BearerAuth
// @Accept multipart/form-data
// @Param file formData file true "Файл"
// @Param prefix query string false "Префикс для ключа (например: users, equipment, models)"
// @Success 201 {object} response.Response
// @Router /api/files [post]
func (r *Repository) FileUpload(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if r.Storage == nil {
		response.InternalError(ctx, errStorageNotConfigured())
		return
	}

	fh, err := ctx.FormFile("file")
	if err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", "Не передан файл (form field: file)", "file")
		return
	}

	f, err := fh.Open()
	if err != nil {
		response.InternalError(ctx, err)
		return
	}
	defer func() { _ = f.Close() }()

	prefix := strings.Trim(ctx.Query("prefix"), "/")
	if prefix == "" {
		prefix = "uploads"
	}

	ext := strings.ToLower(path.Ext(fh.Filename))
	if len(ext) > 16 {
		ext = ""
	}

	key := path.Join(prefix, uuid.NewString()+ext)

	if err := r.Storage.Upload(ctx.Request.Context(), key, f, fh.Size, fh.Header.Get("Content-Type")); err != nil {
		response.InternalError(ctx, err)
		return
	}

	// For closed platform prefer presigned URL
	url, _ := r.Storage.GetPresignedURL(ctx.Request.Context(), key, 15*time.Minute)
	response.Created(ctx, gin.H{
		"key": key,
		"url": url,
	})
}

// FilePresignGet
// @Summary Получить временную ссылку (presigned) на чтение файла из MinIO
// @Tags Files
// @Security BearerAuth
// @Param key query string true "Ключ объекта в бакете (например users/uuid.png)"
// @Param expires query int false "Время жизни ссылки в секундах (по умолчанию 900)"
// @Success 200 {object} response.Response
// @Router /api/files/presign [get]
func (r *Repository) FilePresignGet(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if r.Storage == nil {
		response.InternalError(ctx, errStorageNotConfigured())
		return
	}

	key := strings.TrimLeft(ctx.Query("key"), "/")
	if key == "" {
		response.BadRequest(ctx, "VALIDATION_ERROR", "Не передан key", "key")
		return
	}

	expires := 15 * time.Minute
	if s := strings.TrimSpace(ctx.Query("expires")); s != "" {
		sec, err := strconv.Atoi(s)
		if err != nil || sec <= 0 || sec > 86400 {
			response.BadRequest(ctx, "VALIDATION_ERROR", "expires должен быть числом 1..86400 (сек)", "expires")
			return
		}
		expires = time.Duration(sec) * time.Second
	}

	u, err := r.Storage.GetPresignedURL(ctx.Request.Context(), key, expires)
	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{
		"key":     key,
		"url":     u,
		"expires": int(expires.Seconds()),
	}, nil)
}

func errStorageNotConfigured() error {
	return &storageConfigError{msg: "storage not configured"}
}

type storageConfigError struct{ msg string }

func (e *storageConfigError) Error() string { return e.msg }

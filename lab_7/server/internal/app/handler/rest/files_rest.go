package rest

import (
	"strconv"
	"strings"
	"time"

	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// FileBrowse — листинг объектов в MinIO (для выбора уже загруженных файлов).
// @Summary Список объектов в хранилище MinIO
// @Tags Files
// @Security BearerAuth
// @Param prefix query string false "Префикс ключей"
// @Param recursive query bool false "Рекурсивный обход (по умолчанию true)"
// @Param limit query int false "Макс. число объектов (по умолчанию 50, макс. 500)"
// @Param cursor query string false "Продолжение листинга (значение next_cursor с прошлого ответа)"
// @Success 200 {object} response.Response
// @Router /api/files/browse [get]
func (h *REST) FileBrowse(c *gin.Context) {
	prefix := strings.TrimSpace(c.Query("prefix"))
	recursive := strings.ToLower(strings.TrimSpace(c.DefaultQuery("recursive", "true"))) != "false"
	limit := 50
	if s := strings.TrimSpace(c.Query("limit")); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 1 {
			response.BadRequest(c, "VALIDATION_ERROR", "limit должен быть целым числом ≥ 1", "limit")
			return
		}
		limit = v
	}
	cursor := strings.TrimSpace(c.Query("cursor"))
	data, err := h.svc.FileBrowse(c.Request.Context(), caller(c), prefix, recursive, limit, cursor)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// FileUpload — загрузка файла в MinIO.
// @Summary Загрузить файл в хранилище (MinIO)
// @Tags Files
// @Security BearerAuth
// @Accept multipart/form-data
// @Param file formData file true "Файл"
// @Param prefix query string false "Префикс для ключа (например: users, equipment, models)"
// @Success 201 {object} response.Response
// @Router /api/files [post]
func (h *REST) FileUpload(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", "Не передан файл (form field: file)", "file")
		return
	}
	f, err := fh.Open()
	if err != nil {
		response.InternalError(c, err)
		return
	}
	defer func() { _ = f.Close() }()

	prefix := strings.Trim(c.Query("prefix"), "/")
	keyData, err := h.svc.FileUpload(
		c.Request.Context(), caller(c),
		prefix, fh.Filename, fh.Size, fh.Header.Get("Content-Type"), f,
	)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, keyData)
}

// FilePresignGet — получить временную ссылку на чтение файла.
// @Summary Получить временную ссылку (presigned) на чтение файла из MinIO
// @Tags Files
// @Security BearerAuth
// @Param key query string true "Ключ объекта в бакете"
// @Param expires query int false "Время жизни ссылки в секундах (по умолчанию 900)"
// @Success 200 {object} response.Response
// @Router /api/files/presign [get]
func (h *REST) FilePresignGet(c *gin.Context) {
	key := strings.TrimLeft(c.Query("key"), "/")
	expires := 15 * time.Minute
	if s := strings.TrimSpace(c.Query("expires")); s != "" {
		sec, err := strconv.Atoi(s)
		if err != nil || sec <= 0 || sec > 86400 {
			response.BadRequest(c, "VALIDATION_ERROR", "expires должен быть числом 1..86400 (сек)", "expires")
			return
		}
		expires = time.Duration(sec) * time.Second
	}
	data, err := h.svc.FilePresign(c.Request.Context(), caller(c), key, expires)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// FileDelete — удаление объекта из MinIO.
// @Summary Удалить объект из хранилища
// @Tags Files
// @Security BearerAuth
// @Param key query string true "Ключ объекта"
// @Success 200 {object} response.Response
// @Router /api/files [delete]
func (h *REST) FileDelete(c *gin.Context) {
	key := strings.TrimLeft(strings.TrimSpace(c.Query("key")), "/")
	err := h.svc.FileDelete(c.Request.Context(), caller(c), key)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, map[string]any{"ok": true, "key": key}, nil)
}

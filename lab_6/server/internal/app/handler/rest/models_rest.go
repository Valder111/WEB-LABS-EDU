package rest

import (
	"fmt"
	"net/http"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// ModelList — список моделей оборудования.
// @Summary Список моделей оборудования
// @Tags Models
// @Security BearerAuth
// @Param type_id query int false "Фильтр по ID категории"
// @Param consumable query bool false "Фильтр расходники/нет"
// @Success 200 {object} response.Response
// @Router /api/models [get]
func (h *REST) ModelList(c *gin.Context) {
	items, meta, err := h.svc.ModelList(c.Request.Context(), c.Query("type_id"), c.Query("consumable"))
	if writeAppError(c, err) {
		return
	}
	setCacheHeader(c, meta)
	response.OK(c, items, meta)
}

// ModelQRLabelsPDF — A4 с сеткой QR-этикеток всех активных экземпляров модели.
// @Summary PDF: QR-этикетки экземпляров модели
// @Tags Models
// @Security BearerAuth
// @Produce application/pdf
// @Param id path int true "ID модели"
// @Success 200 {file} file
// @Router /api/models/{id}/qr-labels.pdf [get]
func (h *REST) ModelQRLabelsPDF(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	b, err := h.svc.ModelQRLabelsPDF(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="model-%d-qr-labels.pdf"`, id))
	c.Data(http.StatusOK, "application/pdf", b)
}

// ModelGet — модель оборудования по ID.
// @Summary Получить модель оборудования по ID
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/models/{id} [get]
func (h *REST) ModelGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.svc.ModelGet(c.Request.Context(), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// ModelCreate — создать модель оборудования.
// @Summary Создать модель оборудования (заведующий/админ)
// @Tags Models
// @Security BearerAuth
// @Param model body request.ModelCreateRequest true "Поля модели"
// @Success 201 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/models [post]
func (h *REST) ModelCreate(c *gin.Context) {
	var req request.ModelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.ModelCreate(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// ModelUpdate — изменить модель оборудования.
// @Summary Изменить модель оборудования (заведующий/админ)
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Param model body request.ModelUpdateRequest true "Поля модели"
// @Success 200 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/models/{id} [put]
func (h *REST) ModelUpdate(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.ModelUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.ModelUpdate(c.Request.Context(), caller(c), id, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// ModelDelete — удалить (деактивировать) модель.
// @Summary Удалить модель оборудования (заведующий/админ)
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/models/{id} [delete]
func (h *REST) ModelDelete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.ModelDelete(c.Request.Context(), caller(c), id); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Модель удалена", "id": id}, nil)
}

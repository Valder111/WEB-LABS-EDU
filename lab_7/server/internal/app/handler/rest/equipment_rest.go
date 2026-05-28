package rest

import (
	"fmt"
	"net/http"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// EquipmentList — список экземпляров оборудования с фильтрацией.
// @Summary Список оборудования с фильтрацией
// @Tags Equipment
// @Security BearerAuth
// @Param status query string false "Статус (код)"
// @Param category query string false "Категория"
// @Param location_id query int false "ID локации"
// @Param search query string false "Поиск по названию модели"
// @Param include_inactive query bool false "Включить деактивированные экземпляры (только admin)"
// @Success 200 {object} response.Response
// @Router /api/equipment [get]
func (h *REST) EquipmentList(c *gin.Context) {
	items, meta, err := h.svc.EquipmentList(
		c.Request.Context(),
		caller(c),
		c.Query("status"), c.Query("category"), c.Query("location_id"), c.Query("search"),
		c.Query("include_inactive"),
	)
	if writeAppError(c, err) {
		return
	}
	setCacheHeader(c, meta)
	response.OK(c, items, meta)
}

// EquipmentQRLabelPDF — PDF-этикетка 50×40 мм (инв. №, завод. №, QR).
// @Summary PDF-этикетка QR для экземпляра оборудования
// @Tags Equipment
// @Security BearerAuth
// @Produce application/pdf
// @Param id path int true "ID экземпляра"
// @Success 200 {file} file
// @Router /api/equipment/{id}/qr-label.pdf [get]
func (h *REST) EquipmentQRLabelPDF(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	b, err := h.svc.EquipmentQRLabelPDF(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="equipment-%d-qr-label.pdf"`, id))
	c.Data(http.StatusOK, "application/pdf", b)
}

// EquipmentGet — экземпляр оборудования по ID.
// @Summary Получить оборудование по ID
// @Tags Equipment
// @Security BearerAuth
// @Param id path int true "ID экземпляра"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [get]
func (h *REST) EquipmentGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.svc.EquipmentGet(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// EquipmentCreate — добавить экземпляр оборудования.
// @Summary Добавить оборудование (только admin/заведующий)
// @Tags Equipment
// @Security BearerAuth
// @Param equipment body request.EquipmentCreateRequest true "Данные экземпляра"
// @Success 201 {object} response.Response
// @Failure 403 {object} response.Error
// @Router /api/equipment [post]
func (h *REST) EquipmentCreate(c *gin.Context) {
	var req request.EquipmentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.EquipmentCreate(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// EquipmentUpdate — изменить экземпляр.
// @Summary Изменить оборудование (лаборант/заведующий/админ)
// @Tags Equipment
// @Security BearerAuth
// @Param id path int true "ID экземпляра"
// @Param equipment body request.EquipmentUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [put]
func (h *REST) EquipmentUpdate(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.EquipmentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.EquipmentUpdate(c.Request.Context(), caller(c), id, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// EquipmentDelete — деактивация экземпляра.
// @Summary Удалить оборудование (заведующий/админ)
// @Tags Equipment
// @Security BearerAuth
// @Param id path int true "ID экземпляра"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [delete]
func (h *REST) EquipmentDelete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.EquipmentDelete(c.Request.Context(), caller(c), id); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Оборудование удалено", "id": id}, nil)
}

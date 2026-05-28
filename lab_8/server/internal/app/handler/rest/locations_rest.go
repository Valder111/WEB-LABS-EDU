package rest

import (
	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// LocationList — список локаций.
// @Summary Список локаций
// @Tags Locations
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/locations [get]
func (h *REST) LocationList(c *gin.Context) {
	items, meta, err := h.svc.LocationList(c.Request.Context())
	if writeAppError(c, err) {
		return
	}
	setCacheHeader(c, meta)
	response.OK(c, items, meta)
}

// LocationGet — локация по ID.
// @Summary Получить локацию по ID
// @Tags Locations
// @Security BearerAuth
// @Param id path int true "ID локации"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/locations/{id} [get]
func (h *REST) LocationGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.svc.LocationGet(c.Request.Context(), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// LocationCreate — создать локацию.
// @Summary Создать локацию (заведующий/админ)
// @Tags Locations
// @Security BearerAuth
// @Param location body request.LocationCreateRequest true "Поля локации"
// @Success 201 {object} response.Response
// @Failure 400,403,409 {object} response.Error
// @Router /api/locations [post]
func (h *REST) LocationCreate(c *gin.Context) {
	var req request.LocationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.LocationCreate(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// LocationUpdate — изменить локацию.
// @Summary Изменить локацию (заведующий/админ)
// @Tags Locations
// @Security BearerAuth
// @Param id path int true "ID локации"
// @Param location body request.LocationUpdateRequest true "Поля локации"
// @Success 200 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/locations/{id} [put]
func (h *REST) LocationUpdate(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.LocationUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.LocationUpdate(c.Request.Context(), caller(c), id, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// LocationDelete — удалить (деактивировать) локацию.
// @Summary Удалить локацию (заведующий/админ)
// @Tags Locations
// @Security BearerAuth
// @Param id path int true "ID локации"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/locations/{id} [delete]
func (h *REST) LocationDelete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.LocationDelete(c.Request.Context(), caller(c), id); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Локация удалена", "id": id}, nil)
}

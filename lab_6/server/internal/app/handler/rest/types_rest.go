package rest

import (
	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// TypeList — список типов (категорий) оборудования.
// @Summary Список типов (категорий) оборудования
// @Tags Types
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/types [get]
func (h *REST) TypeList(c *gin.Context) {
	items, meta, err := h.svc.TypeList(c.Request.Context())
	if writeAppError(c, err) {
		return
	}
	setCacheHeader(c, meta)
	response.OK(c, items, meta)
}

// TypeGet — категория по ID.
// @Summary Получить тип (категорию) по ID
// @Tags Types
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/types/{id} [get]
func (h *REST) TypeGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.svc.TypeGet(c.Request.Context(), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// TypeCreate — создать категорию.
// @Summary Создать тип (категорию) оборудования (заведующий/админ)
// @Tags Types
// @Security BearerAuth
// @Param type body request.TypeCreateRequest true "Поля категории"
// @Success 201 {object} response.Response
// @Failure 400,403,409 {object} response.Error
// @Router /api/types [post]
func (h *REST) TypeCreate(c *gin.Context) {
	var req request.TypeCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TypeCreate(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// TypeUpdate — изменить категорию.
// @Summary Изменить тип (категорию) оборудования (заведующий/админ)
// @Tags Types
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Param type body request.TypeUpdateRequest true "Поля категории"
// @Success 200 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/types/{id} [put]
func (h *REST) TypeUpdate(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.TypeUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TypeUpdate(c.Request.Context(), caller(c), id, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// TypeDelete — удалить (деактивировать) категорию.
// @Summary Удалить тип (категорию) оборудования (заведующий/админ)
// @Tags Types
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/types/{id} [delete]
func (h *REST) TypeDelete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.TypeDelete(c.Request.Context(), caller(c), id); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Категория удалена", "id": id}, nil)
}

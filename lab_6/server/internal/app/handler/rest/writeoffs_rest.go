package rest

import (
	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// WriteOffList — список списаний.
// @Summary Список списаний
// @Tags WriteOffs
// @Security BearerAuth
// @Param limit query int false "Лимит записей" default(50)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} response.Response
// @Router /api/writeoffs [get]
func (h *REST) WriteOffList(c *gin.Context) {
	items, meta, err := h.svc.WriteOffList(c.Request.Context(), c.Query("limit"), c.Query("offset"))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, items, meta)
}

// WriteOffGet — списание по ID.
// @Summary Получить списание по ID
// @Tags WriteOffs
// @Security BearerAuth
// @Param id path int true "ID списания"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/writeoffs/{id} [get]
func (h *REST) WriteOffGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.svc.WriteOffGet(c.Request.Context(), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// WriteOffCreate — списать оборудование/расходник.
// @Summary Списать оборудование/расходник (заведующий/админ)
// @Tags WriteOffs
// @Security BearerAuth
// @Param writeoff body request.WriteOffCreateRequest true "Поля списания"
// @Success 201 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/writeoffs [post]
func (h *REST) WriteOffCreate(c *gin.Context) {
	var req request.WriteOffCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.WriteOffCreate(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

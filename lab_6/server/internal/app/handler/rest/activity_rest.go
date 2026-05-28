package rest

import (
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// ActivityList — журнал действий (аудит).
// @Summary Список действий (аудит)
// @Tags Activity
// @Security BearerAuth
// @Param limit query int false "Лимит записей" default(50)
// @Param offset query int false "Смещение" default(0)
// @Param type query string false "Фильтр по типу"
// @Success 200 {object} response.Response
// @Router /api/activity [get]
func (h *REST) ActivityList(c *gin.Context) {
	acts, meta, err := h.svc.ActivityList(c.Request.Context(), c.Query("limit"), c.Query("offset"), c.Query("type"))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, acts, meta)
}

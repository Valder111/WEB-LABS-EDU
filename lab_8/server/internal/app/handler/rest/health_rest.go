package rest

import (
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// HealthCheck — пинг сервиса и БД.
// @Summary Проверка работоспособности сервиса
// @Tags System
// @Success 200 {object} response.Response
// @Router /api/health [get]
func (h *REST) HealthCheck(c *gin.Context) {
	data, err := h.svc.HealthData(c.Request.Context())
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

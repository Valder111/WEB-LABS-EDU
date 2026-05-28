package rest

import (
	"strings"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// TicketCreate — создать заявку-черновик.
// @Summary Создать новую заявку-черновик
// @Tags Tickets
// @Security BearerAuth
// @Param ticket body request.TicketCreateRequest true "Поля для создания"
// @Success 201 {object} response.Response
// @Router /api/tickets [post]
func (h *REST) TicketCreate(c *gin.Context) {
	var req request.TicketCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	t, err := h.svc.TicketCreate(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, t)
}

// TicketList — список заявок (с фильтрацией).
// @Summary Список заявок (с фильтрацией)
// @Tags Tickets
// @Security BearerAuth
// @Param status query string false "Фильтр по статусу"
// @Param author_id query int false "Фильтр по автору"
// @Param laborant_id query int false "Фильтр по исполнителю"
// @Param type query string false "Фильтр по типу"
// @Param panel query string false "Если 1/true — режим панели: админ и менеджер инвентаря получают полный список по правам; без panel — только свои заявки"
// @Description Для роли laborant без author_id/laborant_id: свои заявки + очередь in_progress (без исполнителя или назначенные на этого лаборанта).
// @Success 200 {object} response.Response
// @Router /api/tickets [get]
func (h *REST) TicketList(c *gin.Context) {
	panel := strings.EqualFold(strings.TrimSpace(c.Query("panel")), "1") || strings.EqualFold(strings.TrimSpace(c.Query("panel")), "true")
	tickets, err := h.svc.TicketList(
		c.Request.Context(), caller(c),
		c.Query("status"), c.Query("author_id"), c.Query("laborant_id"), c.Query("type"),
		panel,
	)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, tickets, nil)
}

// TicketGet — заявка по ID с элементами.
// @Summary Получить заявку по ID с элементами
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/tickets/{id} [get]
func (h *REST) TicketGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.TicketGet(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, t, nil)
}

// TicketUpdate — изменить поля заявки (только черновик, только автор).
// @Summary Изменить поля заявки (только черновик, только создатель)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param ticket body request.TicketUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id} [put]
func (h *REST) TicketUpdate(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.TicketUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	t, err := h.svc.TicketUpdate(c.Request.Context(), caller(c), id, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, t, nil)
}

// TicketForm — сформировать заявку (черновик → in_progress).
// @Summary Сформировать заявку (перевод из черновика)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/tickets/{id}/form [put]
func (h *REST) TicketForm(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.TicketForm(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, t, nil)
}

// TicketAccept — принять заявку в работу (назначить исполнителем себя).
// @Summary Принять заявку в работу (лаборант)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id}/accept [put]
func (h *REST) TicketAccept(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.TicketAccept(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, t, nil)
}

// TicketComplete — завершить заявку (только лаборант/админ).
// @Summary Завершить заявку (только модератор)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id}/complete [put]
func (h *REST) TicketComplete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	data, err := h.svc.TicketComplete(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// TicketReject — отклонить заявку (только лаборант/админ).
// @Summary Отклонить заявку (только модератор)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id}/reject [put]
func (h *REST) TicketReject(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	data, err := h.svc.TicketReject(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// TicketDelete — удалить заявку (только черновик, только автор).
// @Summary Удалить заявку (только черновик, только создатель)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id} [delete]
func (h *REST) TicketDelete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	data, err := h.svc.TicketDelete(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// TicketAdminHardDelete — полностью удалить заявку из БД (только админ).
// @Summary Безвозвратно удалить заявку (админ)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 401,403,404 {object} response.Error
// @Router /api/tickets/{id}/hard [delete]
func (h *REST) TicketAdminHardDelete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	data, err := h.svc.TicketAdminHardDelete(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// TicketCancel — отменить чужую заявку (заведующий/админ).
// @Summary Отменить заявку (заведующий/админ; можно чужие)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id}/cancel [put]
func (h *REST) TicketCancel(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	data, err := h.svc.TicketCancel(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

package rest

import (
	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// TicketItemAdd — добавить элемент в заявку-черновик.
// @Summary Добавить оборудование в заявку-черновик
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param item body request.TicketItemAddRequest true "Поля элемента заявки"
// @Success 201 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/tickets/{id}/items [post]
func (h *REST) TicketItemAdd(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.TicketItemAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TicketItemAdd(c.Request.Context(), caller(c), ticketID, &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// TicketItemDelete — удалить элемент по ticket+equipment_id.
// @Summary Удалить оборудование из заявки
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param equipment_id path int true "ID оборудования"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id}/items/{equipment_id} [delete]
func (h *REST) TicketItemDelete(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	eid, ok := parseIDParam(c, "equipment_id")
	if !ok {
		return
	}
	data, err := h.svc.TicketItemDelete(c.Request.Context(), caller(c), ticketID, eid)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// TicketItemDeleteByID — удалить элемент по item_id.
// @Summary Удалить элемент заявки по ID элемента (универсально)
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param item_id path int true "ID элемента заявки"
// @Success 200 {object} response.Response
// @Failure 403,404,409 {object} response.Error
// @Router /api/tickets/{id}/items/by-id/{item_id} [delete]
func (h *REST) TicketItemDeleteByID(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	itemID, ok := parseIDParam(c, "item_id")
	if !ok {
		return
	}
	data, err := h.svc.TicketItemDeleteByID(c.Request.Context(), caller(c), ticketID, itemID)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// TicketItemUpdate — изменить элемент по ticket+equipment_id.
// @Summary Изменить количество или комментарий элемента
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param equipment_id path int true "ID оборудования"
// @Param item body request.TicketItemUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/tickets/{id}/items/{equipment_id} [put]
func (h *REST) TicketItemUpdate(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	eid, ok := parseIDParam(c, "equipment_id")
	if !ok {
		return
	}
	var req request.TicketItemUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TicketItemUpdate(c.Request.Context(), caller(c), ticketID, eid, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// TicketItemUpdateByID — изменить элемент по item_id.
// @Summary Изменить количество или комментарий элемента по ID элемента (универсально)
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param item_id path int true "ID элемента заявки"
// @Param item body request.TicketItemUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 400,403,404,409 {object} response.Error
// @Router /api/tickets/{id}/items/by-id/{item_id} [put]
func (h *REST) TicketItemUpdateByID(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	itemID, ok := parseIDParam(c, "item_id")
	if !ok {
		return
	}
	var req request.TicketItemUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TicketItemUpdateByID(c.Request.Context(), caller(c), ticketID, itemID, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

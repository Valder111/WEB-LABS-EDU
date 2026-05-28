package rest

import (
	"strings"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

func queryPublicOnly(raw string) bool {
	t := strings.TrimSpace(raw)
	return strings.EqualFold(t, "true") || t == "1"
}

// --- Platform documents ---

// PlatformDocumentsList — список документов платформы (без привязки к тикету/модели).
// @Summary Список документов платформы
// @Tags Documents
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Error
// @Router /api/docs [get]
func (h *REST) PlatformDocumentsList(c *gin.Context) {
	items, err := h.svc.PlatformDocumentsList(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, items, nil)
}

// PlatformDocumentAttach — прикрепить документ к платформе (лаборант/зав.инвентарём/админ).
// @Summary Прикрепить документ к платформе
// @Tags Documents
// @Security BearerAuth
// @Param document body request.DocumentAttachRequest true "Данные документа"
// @Success 201 {object} response.Response
// @Failure 400,401,403,409 {object} response.Error
// @Router /api/docs [post]
func (h *REST) PlatformDocumentAttach(c *gin.Context) {
	var req request.DocumentAttachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.PlatformDocumentAttach(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// PlatformDocumentAccessUpdate — изменить доступ документа платформы (публичный/приватный).
// @Summary Изменить доступ документа платформы
// @Tags Documents
// @Security BearerAuth
// @Param doc_id path int true "ID документа"
// @Param access body request.DocumentAccessUpdateRequest true "Доступ документа"
// @Success 200 {object} response.Response
// @Failure 400,401,403,404 {object} response.Error
// @Router /api/docs/{doc_id} [patch]
func (h *REST) PlatformDocumentAccessUpdate(c *gin.Context) {
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	var req request.DocumentAccessUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.PlatformDocumentAccessUpdate(c.Request.Context(), caller(c), docID, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// PlatformDocumentDelete — удалить документ платформы (лаборант/зав.инвентарём/админ или владелец загрузки).
// @Summary Удалить документ платформы
// @Tags Documents
// @Security BearerAuth
// @Param doc_id path int true "ID документа"
// @Success 200 {object} response.Response
// @Failure 401,403,404 {object} response.Error
// @Router /api/docs/{doc_id} [delete]
func (h *REST) PlatformDocumentDelete(c *gin.Context) {
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	if err := h.svc.PlatformDocumentDelete(c.Request.Context(), caller(c), docID); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Документ удалён", "id": docID}, nil)
}

// PlatformDocumentsLinkable — публичные документы платформы без привязки.
// @Summary Документы платформы для привязки
// @Tags Documents
// @Security BearerAuth
// @Router /api/docs/linkable [get]
func (h *REST) PlatformDocumentsLinkable(c *gin.Context) {
	items, err := h.svc.PlatformDocumentsForLink(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, items, nil)
}

// --- Ticket documents ---

// TicketDocumentsList — список документов, прикреплённых к заявке.
// @Summary Список документов заявки
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 401,403,404 {object} response.Error
// @Router /api/tickets/{id}/docs [get]
func (h *REST) TicketDocumentsList(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	items, err := h.svc.TicketDocumentsList(c.Request.Context(), caller(c), ticketID, queryPublicOnly(c.Query("public")))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, items, nil)
}

// TicketDocumentAttach — прикрепить документ к заявке (лаборант/зав.инвентарём/админ).
// @Summary Прикрепить документ к заявке
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param document body request.DocumentAttachRequest true "Данные документа"
// @Success 201 {object} response.Response
// @Failure 400,401,403,404,409 {object} response.Error
// @Router /api/tickets/{id}/docs [post]
func (h *REST) TicketDocumentAttach(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.DocumentAttachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TicketDocumentAttach(c.Request.Context(), caller(c), ticketID, &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// TicketDocumentAccessUpdate — изменить доступ документа заявки (публичный/приватный).
// @Summary Изменить доступ документа заявки
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param doc_id path int true "ID документа"
// @Param access body request.DocumentAccessUpdateRequest true "Доступ документа"
// @Success 200 {object} response.Response
// @Failure 400,401,403,404 {object} response.Error
// @Router /api/tickets/{id}/docs/{doc_id} [patch]
func (h *REST) TicketDocumentAccessUpdate(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	var req request.DocumentAccessUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.TicketDocumentAccessUpdate(c.Request.Context(), caller(c), ticketID, docID, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// TicketDocumentDelete — удалить документ из заявки (лаборант/зав.инвентарём/админ).
// @Summary Удалить документ из заявки
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param doc_id path int true "ID документа"
// @Success 200 {object} response.Response
// @Failure 401,403,404 {object} response.Error
// @Router /api/tickets/{id}/docs/{doc_id} [delete]
func (h *REST) TicketDocumentDelete(c *gin.Context) {
	ticketID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	if err := h.svc.TicketDocumentDelete(c.Request.Context(), caller(c), ticketID, docID); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Документ удалён", "id": docID}, nil)
}

// --- Model documents ---

// ModelDocumentsList — список документов, прикреплённых к модели оборудования.
// @Summary Список документов модели
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Success 200 {object} response.Response
// @Failure 401,403,404 {object} response.Error
// @Router /api/models/{id}/docs [get]
func (h *REST) ModelDocumentsList(c *gin.Context) {
	modelID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	items, err := h.svc.ModelDocumentsList(c.Request.Context(), caller(c), modelID, queryPublicOnly(c.Query("public")))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, items, nil)
}

// ModelDocumentAttach — прикрепить документ к модели (лаборант/зав.инвентарём/админ).
// @Summary Прикрепить документ к модели
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Param document body request.DocumentAttachRequest true "Данные документа"
// @Success 201 {object} response.Response
// @Failure 400,401,403,404,409 {object} response.Error
// @Router /api/models/{id}/docs [post]
func (h *REST) ModelDocumentAttach(c *gin.Context) {
	modelID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.DocumentAttachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.ModelDocumentAttach(c.Request.Context(), caller(c), modelID, &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

// ModelDocumentAccessUpdate — изменить доступ документа модели (публичный/приватный).
// @Summary Изменить доступ документа модели
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Param doc_id path int true "ID документа"
// @Param access body request.DocumentAccessUpdateRequest true "Доступ документа"
// @Success 200 {object} response.Response
// @Failure 400,401,403,404 {object} response.Error
// @Router /api/models/{id}/docs/{doc_id} [patch]
func (h *REST) ModelDocumentAccessUpdate(c *gin.Context) {
	modelID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	var req request.DocumentAccessUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.ModelDocumentAccessUpdate(c.Request.Context(), caller(c), modelID, docID, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

// ModelDocumentDelete — удалить документ из модели (лаборант/зав.инвентарём/админ).
// @Summary Удалить документ из модели
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Param doc_id path int true "ID документа"
// @Success 200 {object} response.Response
// @Failure 401,403,404 {object} response.Error
// @Router /api/models/{id}/docs/{doc_id} [delete]
func (h *REST) ModelDocumentDelete(c *gin.Context) {
	modelID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	if err := h.svc.ModelDocumentDelete(c.Request.Context(), caller(c), modelID, docID); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Документ откреплён", "id": docID}, nil)
}

// --- Equipment instance documents ---

func (h *REST) InstanceDocumentsList(c *gin.Context) {
	instanceID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	items, err := h.svc.InstanceDocumentsList(c.Request.Context(), caller(c), instanceID, queryPublicOnly(c.Query("public")))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, items, nil)
}

func (h *REST) InstanceDocumentAttach(c *gin.Context) {
	instanceID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.DocumentAttachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.InstanceDocumentAttach(c.Request.Context(), caller(c), instanceID, &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, item)
}

func (h *REST) InstanceDocumentAccessUpdate(c *gin.Context) {
	instanceID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	var req request.DocumentAccessUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	item, err := h.svc.InstanceDocumentAccessUpdate(c.Request.Context(), caller(c), instanceID, docID, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, item, nil)
}

func (h *REST) InstanceDocumentDelete(c *gin.Context) {
	instanceID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	docID, ok := parseIDParam(c, "doc_id")
	if !ok {
		return
	}
	if err := h.svc.InstanceDocumentDelete(c.Request.Context(), caller(c), instanceID, docID); writeAppError(c, err) {
		return
	}
	response.OK(c, gin.H{"message": "Документ откреплён", "id": docID}, nil)
}

package repository

import (
	"errors"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/singleton"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TicketItemAdd
// @Summary Добавить оборудование в заявку-черновик
// @Tags TicketItems
// @Param id path int true "ID заявки"
// @Param item body object true "instance_id, quantity, comment, action_type"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/items [post]
func (r *Repository) TicketItemAdd(ctx *gin.Context) {
	ticketID, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	actor := singleton.GetCurrentActor()

	// Парсинг тела запроса
	var req struct {
		InstanceID int    `json:"instance_id" binding:"required"`
		Quantity   int    `json:"quantity" binding:"min=1"`
		Comment    string `json:"comment"`
		ActionType string `json:"action_type" binding:"required,oneof=request repair move write_off return"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	// Проверка: заявка существует и принадлежит пользователю
	var ticket ds.Ticket
	if err := r.DB.Preload("Status").First(&ticket, ticketID).Error; err != nil {
		response.BadRequest(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		return
	}

	if ticket.AuthorID != actor.ID {
		response.Forbidden(ctx, "Только создатель может добавлять в свою заявку")
		return
	}

	if ticket.Status.Code != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно добавлять только в черновик")
		return
	}

	// Проверка: оборудование существует и активно
	var instance ds.EquipmentInstance
	if err := r.DB.Where("id = ? AND is_active = ?", req.InstanceID, true).First(&instance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.BadRequest(ctx, "EQUIPMENT_NOT_FOUND", "Оборудование не найдено или не активно", "instance_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Создание элемента заявки
	item := &ds.TicketItem{
		TicketID:   ticketID,
		InstanceID: req.InstanceID,
		Quantity:   req.Quantity,
		Comment:    req.Comment,
		ActionType: req.ActionType,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := r.DB.Create(item).Error; err != nil {
		// Обработка уникальности (ticket_id + instance_id + action_type)
		if errors.Is(err, gorm.ErrDuplicatedKey) || contains(err.Error(), "unique") {
			response.Conflict(ctx, "ALREADY_EXISTS", "Этот объект с таким действием уже в заявке")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем созданный элемент с подгруженным оборудованием
	_ = r.DB.Preload("Instance").First(&item, item.ID)
	response.Created(ctx, item)
}

// TicketItemDelete
// @Summary Удалить оборудование из заявки
// @Tags TicketItems
// @Param ticket_id path int true "ID заявки"
// @Param equipment_id path int true "ID оборудования"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/tickets/{ticket_id}/items/{equipment_id} [delete]
func (r *Repository) TicketItemDelete(ctx *gin.Context) {
	ticketID, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	instanceID, err := parseID(ctx.Param("equipment_id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_EQUIPMENT_ID", "Некорректный ID оборудования", "equipment_id")
		return
	}

	actor := singleton.GetCurrentActor()

	// Проверка прав на заявку
	var ticket ds.Ticket
	if err := r.DB.Preload("Status").First(&ticket, ticketID).Error; err != nil {
		response.BadRequest(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		return
	}

	if ticket.AuthorID != actor.ID {
		response.Forbidden(ctx, "Только создатель может удалять из своей заявки")
		return
	}

	if ticket.Status.Code != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно удалять только из черновика")
		return
	}

	// Поиск элемента по составному ключу (ticket + instance)
	var item ds.TicketItem
	err = r.DB.Where("ticket_id = ? AND instance_id = ?", ticketID, instanceID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.BadRequest(ctx, "TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "equipment_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// 3. Удаление
	if err := r.DB.Delete(&item).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Элемент удалён из заявки"}, nil)
}

// TicketItemUpdate
// @Summary Изменить количество или комментарий элемента
// @Tags TicketItems
// @Param ticket_id path int true "ID заявки"
// @Param equipment_id path int true "ID оборудования"
// @Param item body object true "quantity, comment"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Router /api/tickets/{ticket_id}/items/{equipment_id} [put]
func (r *Repository) TicketItemUpdate(ctx *gin.Context) {
	ticketID, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	instanceID, err := parseID(ctx.Param("equipment_id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_EQUIPMENT_ID", "Некорректный ID оборудования", "equipment_id")
		return
	}

	actor := singleton.GetCurrentActor()

	// Парсинг тела запроса
	var req struct {
		Quantity int    `json:"quantity" binding:"omitempty,min=1"`
		Comment  string `json:"comment"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	// Проверка прав на заявку
	var ticket ds.Ticket
	if err := r.DB.Preload("Status").First(&ticket, ticketID).Error; err != nil {
		response.BadRequest(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		return
	}

	if ticket.AuthorID != actor.ID {
		response.Forbidden(ctx, "Только создатель может изменять свою заявку")
		return
	}

	if ticket.Status.Code != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно изменять только черновик")
		return
	}

	// Поиск элемента
	var item ds.TicketItem
	err = r.DB.Where("ticket_id = ? AND instance_id = ?", ticketID, instanceID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.BadRequest(ctx, "TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "equipment_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Обновление полей (только если переданы)
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Quantity > 0 {
		updates["quantity"] = req.Quantity
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}

	if len(updates) > 1 { // больше 1, потому что updated_at всегда есть
		if err := r.DB.Model(&item).Updates(updates).Error; err != nil {
			response.InternalError(ctx, err)
			return
		}
	}

	// Возвращаем обновлённый элемент
	_ = r.DB.Preload("Instance").First(&item, item.ID)
	response.OK(ctx, item, nil)
}

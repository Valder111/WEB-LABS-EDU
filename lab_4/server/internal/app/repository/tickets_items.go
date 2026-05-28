package repository

import (
	"errors"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TicketItemAdd
// @Summary Добавить оборудование в заявку-черновик
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param item body TicketItemAddRequest true "Поля элемента заявки"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/tickets/{id}/items [post]
func (r *Repository) TicketItemAdd(ctx *gin.Context) {
	ticketID, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	// Парсинг тела запроса
	var req struct {
		InstanceID *uint  `json:"instance_id"`
		ModelID    *uint  `json:"model_id"`
		Quantity   int    `json:"quantity" binding:"omitempty"`
		Comment    string `json:"comment"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	if req.InstanceID == nil && req.ModelID == nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", "instance_id or model_id is required", "")
		return
	}
	if req.Quantity < 0 {
		// quantity=0 допустим как "по умолчанию 1" (см. ниже)
		response.BadRequest(ctx, "VALIDATION_ERROR", "quantity must be >= 0", "quantity")
		return
	}
	if req.Quantity == 0 {
		req.Quantity = 1
	}

	// Проверка: заявка существует и принадлежит пользователю
	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", ticketID, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может добавлять в свою заявку")
		return
	}

	if ticket.Status != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно добавлять только в черновик")
		return
	}

	var item *ds.TicketItem
	now := time.Now()
	if req.InstanceID != nil {
		// Оборудование (конкретный экземпляр)
		if req.Quantity != 1 {
			response.BadRequest(ctx, "VALIDATION_ERROR", "quantity must be 1 for instance выдачи", "quantity")
			return
		}

		var instance ds.EquipmentInstance
		if err := r.DB.Where("id = ? AND is_active = ?", *req.InstanceID, true).First(&instance).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.NotFound(ctx, "EQUIPMENT_NOT_FOUND", "Оборудование не найдено или не активно", "instance_id")
				return
			}
			response.InternalError(ctx, err)
			return
		}

		var exists ds.TicketItem
		if err := r.DB.Where("ticket_id = ? AND instance_id = ?", ticketID, *req.InstanceID).First(&exists).Error; err == nil {
			response.Conflict(ctx, "ALREADY_EXISTS", "Этот объект уже добавлен в заявку")
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.InternalError(ctx, err)
			return
		}

		item = &ds.TicketItem{
			TicketID:   ticketID,
			ModelID:    instance.ModelID,
			InstanceID: req.InstanceID,
			Quantity:   1,
			Comment:    req.Comment,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
	} else {
		// Расходники (по модели)
		var model ds.EquipmentModel
		if err := r.DB.Where("id = ? AND is_active = ?", *req.ModelID, true).First(&model).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.NotFound(ctx, "MODEL_NOT_FOUND", "Модель не найдена или не активна", "model_id")
				return
			}
			response.InternalError(ctx, err)
			return
		}
		if !model.Is_Consumable {
			response.Conflict(ctx, "NOT_CONSUMABLE", "Эта модель не является расходником; нужно выдавать конкретный экземпляр")
			return
		}

		var exists ds.TicketItem
		if err := r.DB.Where("ticket_id = ? AND model_id = ? AND instance_id IS NULL", ticketID, *req.ModelID).First(&exists).Error; err == nil {
			response.Conflict(ctx, "ALREADY_EXISTS", "Этот расходник уже добавлен в заявку")
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.InternalError(ctx, err)
			return
		}

		item = &ds.TicketItem{
			TicketID:   ticketID,
			ModelID:    *req.ModelID,
			InstanceID: nil,
			Quantity:   req.Quantity,
			Comment:    req.Comment,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
	}

	if err := r.DB.Create(item).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем созданный элемент с подгруженным оборудованием
	_ = r.DB.Preload("Model").Preload("Model.Type").Preload("Instance").Preload("Instance.Model").Preload("Instance.Model.Type").First(&item, item.ID)
	response.Created(ctx, item)
}

// TicketItemDelete
// @Summary Удалить оборудование из заявки
// @Tags TicketItems
// @Security BearerAuth
// @Param ticket_id path int true "ID заявки"
// @Param equipment_id path int true "ID оборудования"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{ticket_id}/items/{equipment_id} [delete]
func (r *Repository) TicketItemDelete(ctx *gin.Context) {
	ticketID, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	instanceID, err := parseUintID(ctx.Param("equipment_id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_EQUIPMENT_ID", "Некорректный ID оборудования", "equipment_id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	// Проверка прав на заявку
	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", ticketID, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может удалять из своей заявки")
		return
	}

	if ticket.Status != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно удалять только из черновика")
		return
	}

	// Поиск элемента по составному ключу (ticket + instance)
	var item ds.TicketItem
	err = r.DB.Where("ticket_id = ? AND instance_id = ?", ticketID, instanceID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "equipment_id")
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

// TicketItemDeleteByID
// @Summary Удалить элемент заявки по ID элемента (универсально)
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param item_id path int true "ID элемента заявки"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/items/by-id/{item_id} [delete]
func (r *Repository) TicketItemDeleteByID(ctx *gin.Context) {
	ticketID, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	itemID, err := parseUintID(ctx.Param("item_id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ITEM_ID", "Некорректный ID элемента заявки", "item_id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	// Проверка прав на заявку
	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", ticketID, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может удалять из своей заявки")
		return
	}
	if ticket.Status != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно удалять только из черновика")
		return
	}

	// Поиск элемента по ID + ticket_id (чтобы не удалить чужое)
	var item ds.TicketItem
	if err := r.DB.Where("id = ? AND ticket_id = ?", itemID, ticketID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "item_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	if err := r.DB.Delete(&item).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Элемент удалён из заявки"}, nil)
}

// TicketItemUpdate
// @Summary Изменить количество или комментарий элемента
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param equipment_id path int true "ID оборудования"
// @Param item body TicketItemUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/items/{equipment_id} [put]
func (r *Repository) TicketItemUpdate(ctx *gin.Context) {
	ticketID, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	instanceID, err := parseUintID(ctx.Param("equipment_id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_EQUIPMENT_ID", "Некорректный ID оборудования", "equipment_id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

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
	if err := r.DB.Where("id = ? AND is_active = ?", ticketID, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может изменять свою заявку")
		return
	}

	if ticket.Status != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно изменять только черновик")
		return
	}

	// Поиск элемента
	var item ds.TicketItem
	err = r.DB.Where("ticket_id = ? AND instance_id = ?", ticketID, instanceID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "equipment_id")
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
	_ = r.DB.Preload("Model").Preload("Model.Type").Preload("Instance").Preload("Instance.Model").Preload("Instance.Model.Type").First(&item, item.ID)
	response.OK(ctx, item, nil)
}

// TicketItemUpdateByID
// @Summary Изменить количество или комментарий элемента по ID элемента (универсально)
// @Tags TicketItems
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param item_id path int true "ID элемента заявки"
// @Param item body TicketItemUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/items/by-id/{item_id} [put]
func (r *Repository) TicketItemUpdateByID(ctx *gin.Context) {
	ticketID, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_TICKET_ID", "Некорректный ID заявки", "ticket_id")
		return
	}

	itemID, err := parseUintID(ctx.Param("item_id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ITEM_ID", "Некорректный ID элемента заявки", "item_id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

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
	if err := r.DB.Where("id = ? AND is_active = ?", ticketID, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может изменять свою заявку")
		return
	}
	if ticket.Status != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно изменять только черновик")
		return
	}

	// Поиск элемента по ID + ticket_id
	var item ds.TicketItem
	if err := r.DB.Where("id = ? AND ticket_id = ?", itemID, ticketID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "item_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Для экземпляра оборудования количество всегда = 1 (см. ds.TicketItem check:qty_for_instance)
	if item.InstanceID != nil && req.Quantity > 0 && req.Quantity != 1 {
		response.BadRequest(ctx, "VALIDATION_ERROR", "quantity must be 1 for instance выдачи", "quantity")
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Quantity > 0 {
		updates["quantity"] = req.Quantity
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}

	if len(updates) > 1 {
		if err := r.DB.Model(&item).Updates(updates).Error; err != nil {
			response.InternalError(ctx, err)
			return
		}
	}

	_ = r.DB.Preload("Model").Preload("Model.Type").Preload("Instance").Preload("Instance.Model").Preload("Instance.Model.Type").First(&item, item.ID)
	response.OK(ctx, item, nil)
}

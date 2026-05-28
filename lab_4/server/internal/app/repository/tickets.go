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

// TicketCreate
// @Summary Создать новую заявку-черновик
// @Tags Tickets
// @Security BearerAuth
// @Param ticket body TicketCreateRequest true "Поля для создания"
// @Success 201 {object} response.Response
// @Router /api/tickets [post]
func (r *Repository) TicketCreate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	var req struct {
		Type        string `json:"type" binding:"required,oneof=repair network hardware software"`
		Name        string `json:"name" binding:"required,max=200"`
		Description string `json:"description"`
		Comment     string `json:"comment"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	now := time.Now()
	ticket := &ds.Ticket{
		Type:        req.Type,
		Status:      "draft",
		Name:        req.Name,
		Description: req.Description,
		Comment:     req.Comment,
		AuthorID:    a.ID,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := r.DB.Create(ticket).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем полную заявку
	_ = r.DB.Preload("Author").Preload("Laborant").First(ticket, ticket.ID)
	response.Created(ctx, ticket)
}

// TicketList
// @Summary Список заявок (с фильтрацией)
// @Tags Tickets
// @Security BearerAuth
// @Param status query string false "Фильтр по статусу"
// @Param author_id query int false "Фильтр по автору"
// @Param laborant_id query int false "Фильтр по исполнителю"
// @Param type query string false "Фильтр по типу"
// @Success 200 {object} response.Response
// @Router /api/tickets [get]
func (r *Repository) TicketList(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	// Получаем фильтры из query-параметров
	status := ctx.Query("status")
	authorID := ctx.Query("author_id")
	laborantID := ctx.Query("laborant_id")
	tType := ctx.Query("type")

	// Базовый запрос
	query := r.DB.Model(&ds.Ticket{}).
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email") // Только нужные поля
		}).
		Preload("Laborant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).
		Where("is_active = ?", true)

	// Применяем фильтры
	if status != "" {
		query = query.Where("status = ?", status)
	}
	// Пользователь может видеть только свои заявки, независимо от author_id в запросе.
	if a.Role == actor.RoleUser {
		query = query.Where("author_id = ?", a.ID)
	} else if authorID != "" {
		query = query.Where("author_id = ?", authorID)
	}
	if laborantID != "" {
		query = query.Where("laborant_id = ?", laborantID)
	}
	if tType != "" {
		query = query.Where("type = ?", tType)
	}

	// Выполнение запроса
	var tickets []ds.Ticket
	if err := query.Find(&tickets).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращение ответа
	// Примечание: поле Items не префлоадим здесь для производительности
	response.OK(ctx, tickets, nil)
}

// TicketGetByID
// @Summary Получить заявку по ID с элементами
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/tickets/{id} [get]
func (r *Repository) TicketGet(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	// Ищем заявку с полными данными
	var ticket ds.Ticket
	err = r.DB.
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email")
		}).
		Preload("Laborant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).
		Preload("Items").
		Preload("Items.Model").
		Preload("Items.Model.Type").
		Preload("Items.Instance").
		Preload("Items.Instance.Model").
		Preload("Items.Instance.Model.Type").
		Where("id = ? AND is_active = ?", id, true).
		First(&ticket).Error

	// Обработка ошибок
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Заявка не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Возвращение ответа
	response.OK(ctx, ticket, nil)
}

// TicketUpdate
// @Summary Изменить поля заявки (только черновик, только создатель)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Param ticket body TicketUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id} [put]
func (r *Repository) TicketUpdate(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	var req struct {
		Type        string `json:"type" binding:"omitempty,oneof=repair network hardware software"`
		Name        string `json:"name" binding:"omitempty,max=200"`
		Description string `json:"description"`
		Comment     string `json:"comment"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Заявка не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Проверка: только создатель может редактировать
	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может редактировать заявку")
		return
	}

	// Проверка: только черновик может быть отредактирован
	if ticket.Status != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно редактировать только черновик")
		return
	}

	// Обновление полей
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}

	if err := r.DB.Model(&ticket).Updates(updates).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем обновлённую заявку
	_ = r.DB.Preload("Author").Preload("Laborant").First(&ticket, id)
	response.OK(ctx, ticket, nil)
}

// TicketForm
// @Summary Сформировать заявку (перевод из черновика)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/form [put]
func (r *Repository) TicketForm(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	err = r.DB.Transaction(func(tx *gorm.DB) error {
		var ticket ds.Ticket
		if err := tx.Preload("Items").Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
			return err
		}

		// Только создатель может формировать заявку
		if ticket.AuthorID != a.ID {
			return errors.New("not_creator")
		}

		// Только черновик может быть сформирован
		if ticket.Status != "draft" {
			return errors.New("invalid_status")
		}

		// Есть хотя бы один элемент в заявке
		if len(ticket.Items) == 0 {
			return errors.New("no_items")
		}

		// Обновляем заявку
		updates := map[string]interface{}{
			"status":     "in_progress",
			"updated_at": time.Now(),
		}

		return tx.Model(&ticket).Updates(updates).Error
	})

	if err != nil {
		switch err.Error() {
		case gorm.ErrRecordNotFound.Error():
			response.NotFound(ctx, "NOT_FOUND", "Заявка не найдена", "id")
		case "not_creator":
			response.Forbidden(ctx, "Только создатель может сформировать заявку")
		case "invalid_status":
			response.Conflict(ctx, "INVALID_STATUS", "Заявка не в статусе черновика")
		case "no_items":
			response.BadRequest(ctx, "NO_ITEMS", "Добавьте хотя бы один элемент в заявку", "")
		default:
			response.InternalError(ctx, err)
		}
		return
	}

	var updated ds.Ticket
	_ = r.DB.
		Preload("Author").
		Preload("Laborant").
		Preload("Items").
		Preload("Items.Model").
		Preload("Items.Model.Type").
		Preload("Items.Instance").
		Preload("Items.Instance.Model").
		Preload("Items.Instance.Model.Type").
		First(&updated, id)
	response.OK(ctx, updated, nil)
}

// TicketComplete
// @Summary Завершить заявку (только модератор)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/complete [put]
func (r *Repository) TicketComplete(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	// Проверка роли: только лаборант или админ
	if !actor.HasRole(a.Role, actor.RoleLaborant) {
		response.Forbidden(ctx, "Только модератор может завершить заявку")
		return
	}

	err = r.DB.Transaction(func(tx *gorm.DB) error {
		var ticket ds.Ticket
		if err := tx.Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
			return err
		}

		// Можно завершить заявку только сформированную или в процессе
		if ticket.Status != "in_progress" {
			return errors.New("invalid_status")
		}

		updates := map[string]interface{}{
			"status":      "done",
			"laborant_id": a.ID,
			"updated_at":  time.Now(),
		}

		return tx.Model(&ticket).Updates(updates).Error
	})

	if err != nil {
		switch err.Error() {
		case gorm.ErrRecordNotFound.Error():
			response.NotFound(ctx, "NOT_FOUND", "Заявка не найдена", "id")
			return
		case "invalid_status":
			response.Conflict(ctx, "INVALID_STATUS", "Недопустимый статус для завершения")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Заявка завершена", "ticket_id": id}, nil)
}

// TicketReject
// @Summary Отклонить заявку (только модератор)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/reject [put]
func (r *Repository) TicketReject(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	if !actor.HasRole(a.Role, actor.RoleLaborant) {
		response.Forbidden(ctx, "Только модератор может отклонить заявку")
		return
	}

	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Можно отклонить только сформированную или в процессе
	if ticket.Status != "in_progress" {
		response.Conflict(ctx, "INVALID_STATUS", "Недопустимый статус для отклонения")
		return
	}

	err = r.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"status":      "cancelled",
			"laborant_id": a.ID,
			"updated_at":  time.Now(),
		}

		return tx.Model(&ticket).Updates(updates).Error
	})

	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Заявка отклонена"}, nil)
}

// TicketDelete
// @Summary Удалить заявку (только черновик, только создатель)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id} [delete]
func (r *Repository) TicketDelete(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}

	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Проверка: только создатель может удалять заявку
	if ticket.AuthorID != a.ID {
		response.Forbidden(ctx, "Только создатель может удалить заявку")
		return
	}

	// Проверка: только черновик может быть удалён
	if ticket.Status != "draft" {
		response.Conflict(ctx, "CANNOT_DELETE", "Можно удалить только черновик")
		return
	}

	// Сначала удаляем элементы заявки, затем деактивируем саму заявку
	err = r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("ticket_id = ?", id).Delete(&ds.TicketItem{}).Error; err != nil {
			return err
		}
		return tx.Model(&ticket).Updates(map[string]interface{}{
			"is_active":  false,
			"updated_at": time.Now(),
		}).Error
	})

	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Заявка удалена"}, nil)
}

// TicketCancel
// @Summary Отменить заявку (заведующий/админ; можно чужие)
// @Tags Tickets
// @Security BearerAuth
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/tickets/{id}/cancel [put]
func (r *Repository) TicketCancel(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Недостаточно прав")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var ticket ds.Ticket
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Заявка не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Черновик “отменять” бессмысленно — его можно удалить только автором.
	if ticket.Status == "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Черновик можно удалить, а не отменить")
		return
	}

	if err := r.DB.Model(&ticket).Updates(map[string]interface{}{
		"status":     "cancelled",
		"updated_at": time.Now(),
	}).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Заявка отменена", "ticket_id": id}, nil)
}

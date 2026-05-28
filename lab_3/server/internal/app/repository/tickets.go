package repository

import (
	"errors"
	"fmt"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/singleton"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TicketCreate
// @Summary Создать новую заявку-черновик
// @Tags Tickets
// @Param ticket body object true "title, description (опционально)"
// @Success 201 {object} response.Response
// @Router /api/tickets [post]
func (r *Repository) TicketCreate(ctx *gin.Context) {
	actor := singleton.GetCurrentActor()

	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Priority    string `json:"priority" binding:"oneof=low medium high critical"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	// Получаем ID статуса "draft"
	var draftStatus ds.TicketStatus
	if err := r.DB.Where("code = ?", "draft").First(&draftStatus).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Генерируем номер заявки
	ticketNumber := fmt.Sprintf("TKT-%d", time.Now().UnixNano()%1000000)

	ticket := &ds.Ticket{
		TicketNumber: ticketNumber,
		Title:        req.Title,
		Description:  req.Description,
		Priority:     req.Priority,
		StatusID:     draftStatus.ID,
		AuthorID:     actor.ID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := r.DB.Create(ticket).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем полную заявку
	_ = r.DB.Preload("Status").Preload("Author").First(ticket, ticket.ID)
	response.Created(ctx, ticket)
}

// TicketList
// @Summary Список заявок (с фильтрацией)
// @Tags Tickets
// @Param status query string false "Фильтр по статусу (код)"
// @Param author_id query int false "Фильтр по автору"
// @Success 200 {object} response.Response
// @Router /api/tickets [get]
func (r *Repository) TicketList(ctx *gin.Context) {
	// Получаем фильтры из query-параметров
	status := ctx.Query("status")
	authorID := ctx.Query("author_id")

	// Базовый запрос
	query := r.DB.Model(&ds.Ticket{}).
		Preload("Status").
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email") // Только нужные поля
		})

	// Применяем фильтры
	if status != "" {
		// Ищем ID статуса по коду через подзапрос
		query = query.Where("status_id = (SELECT id FROM ticket_statuses WHERE code = ?)", status)
	}
	if authorID != "" {
		query = query.Where("author_id = ?", authorID)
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
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/tickets/{id} [get]
func (r *Repository) TicketGet(ctx *gin.Context) {
	// Парсим ID из пути
	idParam := ctx.Param("id")
	var id int
	_, err := fmt.Sscanf(idParam, "%d", &id)
	if err != nil || id <= 0 {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	// Ищем заявку с полными данными
	var ticket ds.Ticket
	err = r.DB.
		Preload("Status").
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email")
		}).
		Preload("Laborant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).
		Preload("Items").          // Загружаем элементы заявки
		Preload("Items.Instance"). // И оборудование внутри элементов
		First(&ticket, id).Error

	// Обработка ошибок
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.BadRequest(ctx, "NOT_FOUND", "Заявка не найдена", "id")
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
// @Param id path int true "ID заявки"
// @Param ticket body object true "title, description, priority"
// @Success 200 {object} response.Response
// @Router /api/tickets/{id} [put]
func (r *Repository) TicketUpdate(ctx *gin.Context) {
	id, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	actor := singleton.GetCurrentActor()

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority" binding:"oneof=low medium high critical"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	var ticket ds.Ticket
	if err := r.DB.Preload("Status").First(&ticket, id).Error; err != nil {
		response.BadRequest(ctx, "NOT_FOUND", "Заявка не найдена", "id")
		return
	}

	// Проверка: только создатель может редактировать
	if ticket.AuthorID != actor.ID {
		response.Forbidden(ctx, "Только создатель может редактировать заявку")
		return
	}

	// Проверка: только черновик может быть отредактирован
	if ticket.Status.Code != "draft" {
		response.Conflict(ctx, "INVALID_STATUS", "Можно редактировать только черновик")
		return
	}

	// Обновление полей
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Priority != "" {
		updates["priority"] = req.Priority
	}

	if err := r.DB.Model(&ticket).Updates(updates).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем обновлённую заявку
	_ = r.DB.Preload("Status").First(&ticket, id)
	response.OK(ctx, ticket, nil)
}

// TicketForm
// @Summary Сформировать заявку (перевод из черновика)
// @Tags Tickets
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Router /api/tickets/{id}/form [put]
func (r *Repository) TicketForm(ctx *gin.Context) {
	id, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	actor := singleton.GetCurrentActor()

	err = r.DB.Transaction(func(tx *gorm.DB) error {
		var ticket ds.Ticket
		if err := tx.Preload("Status").Preload("Items").First(&ticket, id).Error; err != nil {
			return err
		}

		// Только создатель может формировать заявку
		if ticket.AuthorID != actor.ID {
			return errors.New("not_creator")
		}

		// Только черновик может быть сформирован
		if ticket.Status.Code != "draft" {
			return errors.New("invalid_status")
		}

		// Есть хотя бы один элемент в заявке
		if len(ticket.Items) == 0 {
			return errors.New("no_items")
		}

		// Получаем ID статуса "formed"
		var formedStatus ds.TicketStatus
		if err := tx.Where("code = ?", "formed").First(&formedStatus).Error; err != nil {
			return err
		}

		// Обновляем заявку
		updates := map[string]interface{}{
			"status_id":  formedStatus.ID,
			"formed_at":  time.Now(),
			"updated_at": time.Now(),
		}

		return tx.Model(&ticket).Updates(updates).Error
	})

	if err != nil {
		switch err.Error() {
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
	_ = r.DB.Preload("Status").Preload("Items").First(&updated, id)
	response.OK(ctx, updated, nil)
}

// TicketComplete
// @Summary Завершить заявку (только модератор)
// @Tags Tickets
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Router /api/tickets/{id}/complete [put]
func (r *Repository) TicketComplete(ctx *gin.Context) {
	id, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	actor := singleton.GetCurrentActor()

	// Проверка роли: только лаборант или админ
	if actor.Role != "laborant" && actor.Role != "admin" {
		response.Forbidden(ctx, "Только модератор может завершить заявку")
		return
	}

	err = r.DB.Transaction(func(tx *gorm.DB) error {
		var ticket ds.Ticket
		if err := tx.Preload("Status").First(&ticket, id).Error; err != nil {
			return err
		}

		// Можно завершить заявку только сформированную или в процессе
		if ticket.Status.Code != "formed" && ticket.Status.Code != "in_progress" {
			return errors.New("invalid_status")
		}

		// Получаем статус "completed"
		var completedStatus ds.TicketStatus
		if err := tx.Where("code = ?", "completed").First(&completedStatus).Error; err != nil {
			return err
		}

		moderatorID := actor.ID
		updates := map[string]interface{}{
			"status_id":    completedStatus.ID,
			"completed_at": time.Now(),
			"moderator_id": &moderatorID,
			"updated_at":   time.Now(),
		}

		return tx.Model(&ticket).Updates(updates).Error
	})

	if err != nil {
		if err.Error() == "invalid_status" {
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
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Router /api/tickets/{id}/reject [put]
func (r *Repository) TicketReject(ctx *gin.Context) {
	id, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	actor := singleton.GetCurrentActor()

	if actor.Role != "laborant" && actor.Role != "admin" {
		response.Forbidden(ctx, "Только модератор может отклонить заявку")
		return
	}

	var ticket ds.Ticket
	if err := r.DB.Preload("Status").First(&ticket, id).Error; err != nil {
		response.BadRequest(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "id")
		return
	}

	// Можно отклонить только сформированную или в процессе
	if ticket.Status.Code != "formed" && ticket.Status.Code != "in_progress" {
		response.Conflict(ctx, "INVALID_STATUS", "Недопустимый статус для отклонения")
		return
	}

	err = r.DB.Transaction(func(tx *gorm.DB) error {
		var rejectedStatus ds.TicketStatus
		if err := tx.Where("code = ?", "rejected").First(&rejectedStatus).Error; err != nil {
			return err
		}

		moderatorID := actor.ID
		updates := map[string]interface{}{
			"status_id":    rejectedStatus.ID,
			"completed_at": time.Now(),
			"moderator_id": &moderatorID,
			"updated_at":   time.Now(),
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
// @Param id path int true "ID заявки"
// @Success 200 {object} response.Response
// @Router /api/tickets/{id} [delete]
func (r *Repository) TicketDelete(ctx *gin.Context) {
	id, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	actor := singleton.GetCurrentActor()

	var ticket ds.Ticket
	if err := r.DB.Preload("Status").First(&ticket, id).Error; err != nil {
		response.BadRequest(ctx, "TICKET_NOT_FOUND", "Заявка не найдена", "id")
		return
	}

	// Проверка: только создатель может удалять заявку
	if ticket.AuthorID != actor.ID {
		response.Forbidden(ctx, "Только создатель может удалить заявку")
		return
	}

	// Проверка: только черновик может быть удалён
	if ticket.Status.Code != "draft" {
		response.Conflict(ctx, "CANNOT_DELETE", "Можно удалить только черновик")
		return
	}

	// Сначала удаляем элементы заявки, затем саму заявку
	err = r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("ticket_id = ?", id).Delete(&ds.TicketItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&ticket).Error
	})

	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{"message": "Заявка удалена"}, nil)
}

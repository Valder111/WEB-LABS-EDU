package repository

import (
	"errors"
	"fmt"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/singleton"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EquipmentList
// @Summary Список оборудования с фильтрацией
// @Tags Equipment
// @Param status query string false "Статус (код)"
// @Param category query string false "Категория"
// @Param location query string false "Локация"
// @Param search query string false "Поиск по названию модели"
// @Success 200 {object} response.Response
// @Router /api/equipment [get]
func (r *Repository) EquipmentList(ctx *gin.Context) {
	// фильтры: status, category, location, search
	status := ctx.Query("status")
	category := ctx.Query("category")
	location := ctx.Query("location")
	search := ctx.Query("search")

	// базовый запрос
	query := r.DB.Model(&ds.EquipmentInstance{}).
		Where("equipment_instances.is_active = ?", true).
		Preload("Model").
		Preload("Model.Category").
		Preload("Status").
		Preload("Location")

	// применение фильтров
	if status != "" {
		query = query.Joins("JOIN equipment_statuses es ON es.id = equipment_instances.status_id").
			Where("es.code = ?", status)
	}
	if category != "" {
		query = query.Joins("JOIN equipment_models em ON em.id = equipment_instances.model_id").
			Joins("JOIN equipment_categories ec ON ec.id = em.category_id").
			Where("ec.name ILIKE ?", "%"+category+"%")
	}
	if location != "" {
		query = query.Joins("JOIN locations l ON l.id = equipment_instances.location_id").
			Where("l.name ILIKE ? OR l.room = ?", "%"+location+"%", location)
	}
	if search != "" {
		query = query.Joins("JOIN equipment_models em ON em.id = equipment_instances.model_id").
			Where("em.model_name ILIKE ? OR em.manufacturer ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// выполнение запроса
	var items []ds.EquipmentInstance
	if err := query.Find(&items).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// 5. возвращение ответа
	response.OK(ctx, items, &response.Meta{Total: len(items)})
}

// EquipmentGet
// @Summary Получить оборудование по ID
// @Tags Equipment
// @Param id path int true "ID экземпляра"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [get]
func (r *Repository) EquipmentGet(ctx *gin.Context) {
	// Парсинг по ID
	id, err := parseID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	// Поиск в БД с предзагрузкой связанных данных
	var item ds.EquipmentInstance
	err = r.DB.
		Preload("Model").
		Preload("Model.Category").
		Preload("Status").
		Preload("Location").
		Where("id = ? AND is_active = ?", id, true).
		First(&item).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.BadRequest(ctx, "NOT_FOUND", "Оборудование не найдено", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Возвращаем ответ
	response.OK(ctx, item, nil)
}

// EquipmentCreate
// @Summary Добавить оборудование (только admin)
// @Tags Equipment
// @Security BearerAuth
// @Param equipment body object true "Данные экземпляра"
// @Success 201 {object} response.Response
// @Failure 403 {object} response.Error
// @Router /api/equipment [post]
func (r *Repository) EquipmentCreate(ctx *gin.Context) {
	// только admin может добавлять оборудование
	actor := singleton.GetCurrentActor()
	if actor.Role != "admin" {
		response.Forbidden(ctx, "Только администратор может добавлять оборудование")
		return
	}

	// Парсинг входныъ данных
	var req struct {
		ModelID         int      `json:"model_id" binding:"required"`
		LocationID      *int     `json:"location_id"`
		SerialNumber    string   `json:"serial_number"`
		InventoryNumber string   `json:"inventory_number" binding:"required"`
		PurchaseDate    *string  `json:"purchase_date"`
		PurchasePrice   *float64 `json:"purchase_price"`
		Supplier        string   `json:"supplier"`
		Notes           string   `json:"notes"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	// Модель должна существовать и быть активной
	var model ds.EquipmentModel
	if err := r.DB.Where("id = ? AND is_active = ?", req.ModelID, true).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.BadRequest(ctx, "MODEL_NOT_FOUND", "Модель не найдена или не активна", "model_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// inventory_number должен быть уникален среди активных экземпляров
	var exists int64
	r.DB.Model(&ds.EquipmentInstance{}).
		Where("inventory_number = ? AND is_active = ?", req.InventoryNumber, true).
		Count(&exists)
	if exists > 0 {
		response.Conflict(ctx, "INVENTORY_EXISTS", "Экземпляр с таким инвентарным номером уже существует")
		return
	}

	// Подготовка данных для сохранения
	now := time.Now()
	actorID := actor.ID
	statusID := r.getStatusID("available") // статус по умолчанию - "available"

	instance := &ds.EquipmentInstance{
		ModelID:         req.ModelID,
		LocationID:      req.LocationID,
		StatusID:        statusID,
		SerialNumber:    req.SerialNumber,
		InventoryNumber: req.InventoryNumber,
		QRToken:         uuid.New(), // Автогенерация UUID
		PurchaseDate:    parseDate(req.PurchaseDate),
		PurchasePrice:   req.PurchasePrice,
		Supplier:        req.Supplier,
		Notes:           req.Notes,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
		CreatedBy:       &actorID,
		UpdatedBy:       &actorID,
	}

	// Сохранение в БД
	if err := r.DB.Create(instance).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Логирование активности
	_ = r.logActivity(actor.ID, "equipment_instance", instance.ID, "create", nil, instance)

	// Возвращение ответа
	response.Created(ctx, instance)
}

// парсинг даты из строки "2006-01-02"
func parseDate(dateStr *string) *time.Time {
	if dateStr == nil || *dateStr == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *dateStr)
	if err != nil {
		return nil
	}
	return &t
}

// получение ID статуса по коду
func (r *Repository) getStatusID(code string) int {
	var status ds.EquipmentStatus
	r.DB.Where("code = ?", code).First(&status)
	return status.ID
}

// запись в журнал активности
func (r *Repository) logActivity(userID int, entityType string, entityID int, action string, old, new interface{}) error {
	return r.DB.Create(&ds.ActivityLog{
		UserID:      &userID,
		EntityType:  entityType,
		EntityID:    entityID,
		Action:      action,
		OldValues:   toJSON(old),
		NewValues:   toJSON(new),
		Description: fmt.Sprintf("%s: %s", action, entityType),
		CreatedAt:   time.Now(),
	}).Error
}

// заглушка для конвертации в JSON
func toJSON(v interface{}) string {
	if v == nil {
		return "null"
	}
	// JSON-Marshal в будущем
	return "{}"
}

package repository

import (
	"errors"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EquipmentList
// @Summary Список оборудования с фильтрацией
// @Tags Equipment
// @Security BearerAuth
// @Param status query string false "Статус (код)"
// @Param category query string false "Категория"
// @Param search query string false "Поиск по названию модели"
// @Success 200 {object} response.Response
// @Router /api/equipment [get]
func (r *Repository) EquipmentList(ctx *gin.Context) {
	// фильтры: status, category, search
	status := ctx.Query("status")
	category := ctx.Query("category")
	search := ctx.Query("search")

	// базовый запрос
	query := r.DB.Model(&ds.EquipmentInstance{}).
		Where("equipment_instances.is_active = ?", true).
		Preload("Model").
		Preload("Model.Type")

	// применение фильтров
	if status != "" {
		query = query.Where("equipment_instances.status = ?", status)
	}
	if category != "" {
		query = query.Joins("JOIN equipment_models em ON em.id = equipment_instances.model_id").
			Joins("JOIN equipment_categories ec ON ec.id = em.type_id").
			Where("ec.name ILIKE ?", "%"+category+"%")
	}
	if search != "" {
		query = query.Joins("JOIN equipment_models em ON em.id = equipment_instances.model_id").
			Where("em.name ILIKE ?", "%"+search+"%")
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
// @Security BearerAuth
// @Param id path int true "ID экземпляра"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [get]
func (r *Repository) EquipmentGet(ctx *gin.Context) {
	// Парсинг по ID
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	// Поиск в БД с предзагрузкой связанных данных
	var item ds.EquipmentInstance
	err = r.DB.
		Preload("Model").
		Preload("Model.Type").
		Where("id = ? AND is_active = ?", id, true).
		First(&item).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Оборудование не найдено", "id")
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
// @Param equipment body EquipmentCreateRequest true "Данные экземпляра"
// @Success 201 {object} response.Response
// @Failure 403 {object} response.Error
// @Router /api/equipment [post]
func (r *Repository) EquipmentCreate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может добавлять оборудование")
		return
	}

	// Парсинг входныъ данных
	var req struct {
		ModelID  uint   `json:"model_id" binding:"required"`
		Status   string `json:"status" binding:"omitempty,oneof=available in_use maintenance written_off"`
		Name     string `json:"name"`
		Img      string `json:"img"`
		Comment  string `json:"comment"`
		IsActive *bool  `json:"is_active"`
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

	// Подготовка данных для сохранения
	now := time.Now()
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	instance := &ds.EquipmentInstance{
		ModelID:   req.ModelID,
		Status:    "available",
		Name:      req.Name,
		QRToken:   uuid.New(),
		Img:       req.Img,
		Comment:   req.Comment,
		IsActive:  isActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if req.Status != "" {
		instance.Status = req.Status
	}

	// Сохранение в БД
	if err := r.DB.Create(instance).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		Activity:  "equipment_create",
		Type:      "equipment",
		Comment:   a.Username,
		CreatedAt: time.Now(),
	}).Error

	// Возвращение ответа
	response.Created(ctx, instance)
}

// EquipmentUpdate
// @Summary Изменить оборудование (лаборант/заведующий/админ)
// @Tags Equipment
// @Security BearerAuth
// @Param id path int true "ID экземпляра"
// @Param equipment body EquipmentUpdateRequest true "Поля для обновления"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [put]
func (r *Repository) EquipmentUpdate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleLaborant, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Недостаточно прав")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var instance ds.EquipmentInstance
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&instance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Оборудование не найдено", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var req struct {
		Status   string `json:"status" binding:"omitempty,oneof=available in_use maintenance written_off"`
		Name     string `json:"name" binding:"omitempty,max=200"`
		Img      string `json:"img"`
		Comment  string `json:"comment"`
		IsActive *bool  `json:"is_active"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Img != "" {
		updates["img"] = req.Img
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}
	// Лаборанту не даём выключать запись (деактивация = удаление по сути)
	if req.IsActive != nil {
		if a.Role == actor.RoleLaborant && *req.IsActive == false {
			response.Forbidden(ctx, "Лаборант не может деактивировать оборудование")
			return
		}
		updates["is_active"] = *req.IsActive
	}

	if err := r.DB.Model(&instance).Updates(updates).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		Activity:  "equipment_update",
		Type:      "equipment",
		Comment:   a.Username,
		CreatedAt: time.Now(),
	}).Error

	_ = r.DB.Preload("Model").Preload("Model.Type").First(&instance, id)
	response.OK(ctx, instance, nil)
}

// EquipmentDelete
// @Summary Удалить оборудование (заведующий/админ)
// @Tags Equipment
// @Security BearerAuth
// @Param id path int true "ID экземпляра"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/equipment/{id} [delete]
func (r *Repository) EquipmentDelete(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может удалять оборудование")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var instance ds.EquipmentInstance
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&instance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Оборудование не найдено", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	if err := r.DB.Model(&instance).Updates(map[string]interface{}{
		"is_active":  false,
		"updated_at": time.Now(),
	}).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		Activity:  "equipment_delete",
		Type:      "equipment",
		Comment:   a.Username,
		CreatedAt: time.Now(),
	}).Error

	response.OK(ctx, gin.H{"message": "Оборудование удалено", "id": id}, nil)
}

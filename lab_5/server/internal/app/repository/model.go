package repository

import (
	"errors"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ModelList
// @Summary Список моделей оборудования
// @Tags Models
// @Security BearerAuth
// @Param type_id query int false "Фильтр по ID категории"
// @Param consumable query bool false "Фильтр расходники/нет"
// @Success 200 {object} response.Response
// @Router /api/models [get]
func (r *Repository) ModelList(ctx *gin.Context) {
	typeIDStr := ctx.Query("type_id")
	consumableStr := ctx.Query("consumable")

	query := r.DB.Model(&ds.EquipmentModel{}).
		Where("equipment_models.is_active = ?", true).
		Preload("Type").
		Order("equipment_models.id ASC")

	if typeIDStr != "" {
		typeID, err := parseUintID(typeIDStr)
		if err != nil {
			response.BadRequest(ctx, "INVALID_TYPE_ID", "Некорректный type_id", "type_id")
			return
		}
		query = query.Where("type_id = ?", typeID)
	}
	if consumableStr != "" {
		if consumableStr == "true" || consumableStr == "1" || consumableStr == "yes" {
			query = query.Where("is__consumable = ?", true)
		} else if consumableStr == "false" || consumableStr == "0" || consumableStr == "no" {
			query = query.Where("is__consumable = ?", false)
		} else {
			response.BadRequest(ctx, "INVALID_CONSUMABLE", "Некорректный consumable", "consumable")
			return
		}
	}

	var items []ds.EquipmentModel
	if err := query.Find(&items).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	r.hydrateImgURLs(ctx.Request.Context(), items)
	response.OK(ctx, items, &response.Meta{Total: len(items)})
}

// ModelGet
// @Summary Получить модель оборудования по ID
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/models/{id} [get]
func (r *Repository) ModelGet(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.EquipmentModel
	if err := r.DB.Preload("Type").Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Модель не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	r.hydrateImgURLs(ctx.Request.Context(), &item)
	response.OK(ctx, item, nil)
}

// ModelCreate
// @Summary Создать модель оборудования (заведующий/админ)
// @Tags Models
// @Security BearerAuth
// @Param model body request.ModelCreateRequest true "Поля модели"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/models [post]
func (r *Repository) ModelCreate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может создавать модели")
		return
	}

	var req request.ModelCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	var cat ds.EquipmentCategory
	if err := r.DB.Where("id = ? AND is_active = ?", req.TypeID, true).First(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "TYPE_NOT_FOUND", "Категория не найдена или не активна", "type_id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Защитимся от дубликатов в рамках категории
	var exists ds.EquipmentModel
	if err := r.DB.Where("type_id = ? AND lower(name) = lower(?)", req.TypeID, req.Name).First(&exists).Error; err == nil {
		response.Conflict(ctx, "ALREADY_EXISTS", "Модель с таким названием уже существует в этой категории")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.InternalError(ctx, err)
		return
	}

	now := time.Now()
	item := &ds.EquipmentModel{
		TypeID:        req.TypeID,
		Name:          req.Name,
		Description:   req.Description,
		Is_Consumable: req.IsConsumable,
		Count:         req.Count,
		Img:           req.Img,
		Comment:       req.Comment,
		IsActive:      true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if req.IsActive != nil {
		item.IsActive = *req.IsActive
	}

	if item.Is_Consumable && item.Count < 0 {
		response.BadRequest(ctx, "VALIDATION_ERROR", "count must be >= 0", "count")
		return
	}
	if !item.Is_Consumable {
		item.Count = 0
	}

	if err := r.DB.Create(item).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		UserID:     &a.ID,
		EntityType: "model",
		EntityID:   &item.ID,
		Activity:   "model_create",
		Type:       "models",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	_ = r.DB.Preload("Type").First(&item, item.ID)
	r.hydrateImgURLs(ctx.Request.Context(), item)
	response.Created(ctx, item)
}

// ModelUpdate
// @Summary Изменить модель оборудования (заведующий/админ)
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Param model body request.ModelUpdateRequest true "Поля модели"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/models/{id} [put]
func (r *Repository) ModelUpdate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может изменять модели")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.EquipmentModel
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Модель не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var req request.ModelUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now()}

	if req.TypeID != nil && *req.TypeID != item.TypeID {
		var cat ds.EquipmentCategory
		if err := r.DB.Where("id = ? AND is_active = ?", *req.TypeID, true).First(&cat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.NotFound(ctx, "TYPE_NOT_FOUND", "Категория не найдена или не активна", "type_id")
				return
			}
			response.InternalError(ctx, err)
			return
		}
		updates["type_id"] = *req.TypeID
	}

	if req.Name != nil && *req.Name != "" && *req.Name != item.Name {
		// Проверка дубликата в категории (учитывая возможную смену type_id)
		newTypeID := item.TypeID
		if v, ok := updates["type_id"]; ok {
			newTypeID = v.(uint)
		}
		var exists ds.EquipmentModel
		if err := r.DB.Where("type_id = ? AND lower(name) = lower(?) AND id <> ?", newTypeID, *req.Name, id).First(&exists).Error; err == nil {
			response.Conflict(ctx, "ALREADY_EXISTS", "Модель с таким названием уже существует в этой категории")
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.InternalError(ctx, err)
			return
		}
		updates["name"] = *req.Name
	}

	if req.IsConsumable != nil {
		updates["is__consumable"] = *req.IsConsumable
		// Если переводим в не-расходник — счётчик обнуляем
		if *req.IsConsumable == false {
			updates["count"] = 0
		}
	}

	if req.Count != nil {
		// count разрешаем менять только для расходников
		isConsumable := item.Is_Consumable
		if v, ok := updates["is__consumable"]; ok {
			isConsumable = v.(bool)
		}
		if !isConsumable {
			response.Conflict(ctx, "NOT_CONSUMABLE", "count можно менять только для расходников")
			return
		}
		if *req.Count < 0 {
			response.BadRequest(ctx, "VALIDATION_ERROR", "count must be >= 0", "count")
			return
		}
		updates["count"] = *req.Count
	}

	if req.Img != nil {
		updates["img"] = *req.Img
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Comment != nil {
		updates["comment"] = *req.Comment
	}

	if req.IsActive != nil && *req.IsActive == false {
		// Нельзя удалить модель, если есть активные объекты (instances)
		var cnt int64
		if err := r.DB.Model(&ds.EquipmentInstance{}).Where("model_id = ? AND is_active = ?", id, true).Count(&cnt).Error; err != nil {
			response.InternalError(ctx, err)
			return
		}
		if cnt > 0 {
			response.Conflict(ctx, "HAS_INSTANCES", "Нельзя удалить модель: к ней привязаны объекты оборудования")
			return
		}
		updates["is_active"] = false
	} else if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if err := r.DB.Model(&item).Updates(updates).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		UserID:     &a.ID,
		EntityType: "model",
		EntityID:   &item.ID,
		Activity:   "model_update",
		Type:       "models",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	_ = r.DB.Preload("Type").First(&item, id)
	r.hydrateImgURLs(ctx.Request.Context(), &item)
	response.OK(ctx, item, nil)
}

// ModelDelete
// @Summary Удалить модель оборудования (заведующий/админ)
// @Tags Models
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/models/{id} [delete]
func (r *Repository) ModelDelete(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может удалять модели")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.EquipmentModel
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Модель не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var cnt int64
	if err := r.DB.Model(&ds.EquipmentInstance{}).Where("model_id = ? AND is_active = ?", id, true).Count(&cnt).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}
	if cnt > 0 {
		response.Conflict(ctx, "HAS_INSTANCES", "Нельзя удалить модель: к ней привязаны объекты оборудования")
		return
	}

	if err := r.DB.Model(&item).Updates(map[string]interface{}{
		"is_active":  false,
		"updated_at": time.Now(),
	}).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		UserID:     &a.ID,
		EntityType: "model",
		EntityID:   &item.ID,
		Activity:   "model_delete",
		Type:       "models",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	response.OK(ctx, gin.H{"message": "Модель удалена", "id": id}, nil)
}

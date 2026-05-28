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

// TypeList
// @Summary Список типов (категорий) оборудования
// @Tags Types
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/types [get]
func (r *Repository) TypeList(ctx *gin.Context) {
	var items []ds.EquipmentCategory
	if err := r.DB.
		Where("is_active = ?", true).
		Order("id ASC").
		Find(&items).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}
	r.hydrateImgURLs(ctx.Request.Context(), items)
	response.OK(ctx, items, &response.Meta{Total: len(items)})
}

// TypeGet
// @Summary Получить тип (категорию) оборудования по ID
// @Tags Types
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/types/{id} [get]
func (r *Repository) TypeGet(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.EquipmentCategory
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Категория не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	r.hydrateImgURLs(ctx.Request.Context(), &item)
	response.OK(ctx, item, nil)
}

// TypeCreate
// @Summary Создать тип (категорию) оборудования (заведующий/админ)
// @Tags Types
// @Security BearerAuth
// @Param type body request.TypeCreateRequest true "Поля категории"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/types [post]
func (r *Repository) TypeCreate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может создавать категории")
		return
	}

	var req request.TypeCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	var exists ds.EquipmentCategory
	if err := r.DB.Where("lower(name) = lower(?)", req.Name).First(&exists).Error; err == nil {
		response.Conflict(ctx, "ALREADY_EXISTS", "Категория с таким названием уже существует")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.InternalError(ctx, err)
		return
	}

	now := time.Now()
	item := &ds.EquipmentCategory{
		Name:        req.Name,
		Description: req.Description,
		Img:         req.Img,
		Comment:     req.Comment,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if req.IsActive != nil {
		item.IsActive = *req.IsActive
	}

	if err := r.DB.Create(item).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	_ = r.DB.Create(&ds.ActivityLog{
		UserID:     &a.ID,
		EntityType: "type",
		EntityID:   &item.ID,
		Activity:   "type_create",
		Type:       "types",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	r.hydrateImgURLs(ctx.Request.Context(), item)
	response.Created(ctx, item)
}

// TypeUpdate
// @Summary Изменить тип (категорию) оборудования (заведующий/админ)
// @Tags Types
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Param type body request.TypeUpdateRequest true "Поля категории"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/types/{id} [put]
func (r *Repository) TypeUpdate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может изменять категории")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.EquipmentCategory
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Категория не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var req request.TypeUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Name != "" && req.Name != item.Name {
		var exists ds.EquipmentCategory
		if err := r.DB.Where("lower(name) = lower(?) AND id <> ?", req.Name, id).First(&exists).Error; err == nil {
			response.Conflict(ctx, "ALREADY_EXISTS", "Категория с таким названием уже существует")
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.InternalError(ctx, err)
			return
		}
		updates["name"] = req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Img != nil {
		updates["img"] = *req.Img
	}
	if req.Comment != nil {
		updates["comment"] = *req.Comment
	}
	if req.IsActive != nil && *req.IsActive == false {
		// Запрещаем деактивацию категории, если есть активные модели
		var cnt int64
		if err := r.DB.Model(&ds.EquipmentModel{}).Where("type_id = ? AND is_active = ?", id, true).Count(&cnt).Error; err != nil {
			response.InternalError(ctx, err)
			return
		}
		if cnt > 0 {
			response.Conflict(ctx, "HAS_MODELS", "Нельзя удалить категорию: к ней привязаны модели")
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
		EntityType: "type",
		EntityID:   &item.ID,
		Activity:   "type_update",
		Type:       "types",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	_ = r.DB.First(&item, id)
	r.hydrateImgURLs(ctx.Request.Context(), &item)
	response.OK(ctx, item, nil)
}

// TypeDelete
// @Summary Удалить тип (категорию) оборудования (заведующий/админ)
// @Tags Types
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/types/{id} [delete]
func (r *Repository) TypeDelete(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может удалять категории")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.EquipmentCategory
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Категория не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var cnt int64
	if err := r.DB.Model(&ds.EquipmentModel{}).Where("type_id = ? AND is_active = ?", id, true).Count(&cnt).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}
	if cnt > 0 {
		response.Conflict(ctx, "HAS_MODELS", "Нельзя удалить категорию: к ней привязаны модели")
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
		EntityType: "type",
		EntityID:   &item.ID,
		Activity:   "type_delete",
		Type:       "types",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	response.OK(ctx, gin.H{"message": "Категория удалена", "id": id}, nil)
}

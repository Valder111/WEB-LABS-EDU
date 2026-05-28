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

// LocationList
// @Summary Список локаций
// @Tags Locations
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/locations [get]
func (r *Repository) LocationList(ctx *gin.Context) {
	var items []ds.Location
	if err := r.DB.Where("is_active = ?", true).Order("id ASC").Find(&items).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}
	response.OK(ctx, items, &response.Meta{Total: len(items)})
}

// LocationGet
// @Summary Получить локацию по ID
// @Tags Locations
// @Security BearerAuth
// @Param id path int true "ID локации"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/locations/{id} [get]
func (r *Repository) LocationGet(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.Location
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Локация не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	response.OK(ctx, item, nil)
}

// LocationCreate
// @Summary Создать локацию (заведующий/админ)
// @Tags Locations
// @Security BearerAuth
// @Param location body request.LocationCreateRequest true "Поля локации"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/locations [post]
func (r *Repository) LocationCreate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может создавать локации")
		return
	}

	var req request.LocationCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	var exists ds.Location
	if err := r.DB.Where("lower(name) = lower(?) AND is_active = ?", req.Name, true).First(&exists).Error; err == nil {
		response.Conflict(ctx, "ALREADY_EXISTS", "Локация с таким названием уже существует")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.InternalError(ctx, err)
		return
	}

	now := time.Now()
	item := &ds.Location{
		Name:        req.Name,
		Description: req.Description,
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
		EntityType: "location",
		EntityID:   &item.ID,
		Activity:   "location_create",
		Type:       "locations",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	response.Created(ctx, item)
}

// LocationUpdate
// @Summary Изменить локацию (заведующий/админ)
// @Tags Locations
// @Security BearerAuth
// @Param id path int true "ID локации"
// @Param location body request.LocationUpdateRequest true "Поля локации"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/locations/{id} [put]
func (r *Repository) LocationUpdate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может изменять локации")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.Location
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Локация не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var req request.LocationUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Name != nil && *req.Name != "" && *req.Name != item.Name {
		var exists ds.Location
		if err := r.DB.Where("lower(name) = lower(?) AND id <> ? AND is_active = ?", *req.Name, id, true).First(&exists).Error; err == nil {
			response.Conflict(ctx, "ALREADY_EXISTS", "Локация с таким названием уже существует")
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.InternalError(ctx, err)
			return
		}
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Comment != nil {
		updates["comment"] = *req.Comment
	}
	if req.IsActive != nil && *req.IsActive == false {
		// Нельзя удалять локацию, если к ней привязаны активные экземпляры
		var cnt int64
		if err := r.DB.Model(&ds.EquipmentInstance{}).Where("location_id = ? AND is_active = ?", id, true).Count(&cnt).Error; err != nil {
			response.InternalError(ctx, err)
			return
		}
		if cnt > 0 {
			response.Conflict(ctx, "HAS_INSTANCES", "Нельзя удалить локацию: к ней привязано оборудование")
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
		EntityType: "location",
		EntityID:   &item.ID,
		Activity:   "location_update",
		Type:       "locations",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	_ = r.DB.First(&item, id)
	response.OK(ctx, item, nil)
}

// LocationDelete
// @Summary Удалить локацию (заведующий/админ)
// @Tags Locations
// @Security BearerAuth
// @Param id path int true "ID локации"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/locations/{id} [delete]
func (r *Repository) LocationDelete(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может удалять локации")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.Location
	if err := r.DB.Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Локация не найдена", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	var cnt int64
	if err := r.DB.Model(&ds.EquipmentInstance{}).Where("location_id = ? AND is_active = ?", id, true).Count(&cnt).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}
	if cnt > 0 {
		response.Conflict(ctx, "HAS_INSTANCES", "Нельзя удалить локацию: к ней привязано оборудование")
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
		EntityType: "location",
		EntityID:   &item.ID,
		Activity:   "location_delete",
		Type:       "locations",
		Comment:    a.Username,
		CreatedAt:  time.Now(),
	}).Error

	response.OK(ctx, gin.H{"message": "Локация удалена", "id": id}, nil)
}

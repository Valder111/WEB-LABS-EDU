package service

import (
	"context"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/parseid"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/datacache"
)

func (s *Service) ModelList(ctx context.Context, typeIDStr, consumableStr string) ([]ds.EquipmentModel, *response.Meta, error) {
	var typeIDPtr *uint
	if typeIDStr != "" {
		id, err := parseid.Uint(typeIDStr)
		if err != nil {
			return nil, nil, apperr.BadRequest("INVALID_TYPE_ID", "Некорректный type_id", "type_id")
		}
		typeIDPtr = &id
	}
	var consPtr *bool
	if consumableStr != "" {
		switch consumableStr {
		case "true", "1", "yes":
			v := true
			consPtr = &v
		case "false", "0", "no":
			v := false
			consPtr = &v
		default:
			return nil, nil, apperr.BadRequest("INVALID_CONSUMABLE", "Некорректный consumable", "consumable")
		}
	}
	key := datacache.KeyModelsList(typeIDStr, consumableStr)
	cacheStatus := "miss"
	var items []ds.EquipmentModel
	if hit, _ := datacache.GetJSON(ctx, key, &items); hit {
		cacheStatus = "hit"
	} else {
		if err := s.repo.ModelsQueryActive(ctx, typeIDPtr, consPtr).Find(&items).Error; err != nil {
			return nil, nil, err
		}
		_ = datacache.SetJSON(ctx, key, items, datacache.TTLModels())
	}
	s.repo.HydrateImgURLs(ctx, items)
	return items, &response.Meta{Total: len(items), Cache: cacheStatus}, nil
}

func (s *Service) ModelGet(ctx context.Context, id uint) (*ds.EquipmentModel, error) {
	item, err := s.repo.ModelGetActivePreloadType(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Модель не найдена", "id")
		}
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, item)
	return item, nil
}

func (s *Service) ModelCreate(ctx context.Context, c *Caller, req *request.ModelCreateRequest) (*ds.EquipmentModel, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может создавать модели", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	if _, err := s.repo.TypeGetActive(ctx, req.TypeID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TYPE_NOT_FOUND", "Категория не найдена или не активна", "type_id")
		}
		return nil, err
	}
	if _, err := s.repo.ModelFindDuplicateInType(ctx, req.TypeID, req.Name); err == nil {
		return nil, apperr.Conflict("ALREADY_EXISTS", "Модель с таким названием уже существует в этой категории")
	} else if !repository.IsRecordNotFound(err) {
		return nil, err
	}
	if !req.IsConsumable && req.Count != 0 {
		return nil, apperr.BadRequest("COUNT_NOT_ALLOWED", "Для нерасходника количество не задаётся: оно считается по активным экземплярам", "count")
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
		return nil, apperr.BadRequest("VALIDATION_ERROR", "count must be >= 0", "count")
	}
	if !item.Is_Consumable {
		item.Count = 0
	}
	if err := s.repo.ModelCreate(ctx, item); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "model",
		EntityID:   &item.ID,
		Activity:   "model_create",
		Type:       "models",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	out, err := s.repo.ModelFirstPreloadType(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateModels(ctx)
	datacache.InvalidateEquipment(ctx)
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func (s *Service) ModelUpdate(ctx context.Context, c *Caller, id uint, req *request.ModelUpdateRequest) (*ds.EquipmentModel, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может изменять модели", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	item, err := s.repo.ModelGetActivePreloadType(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Модель не найдена", "id")
		}
		return nil, err
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.TypeID != nil && *req.TypeID != item.TypeID {
		if _, err := s.repo.TypeGetActive(ctx, *req.TypeID); err != nil {
			if repository.IsRecordNotFound(err) {
				return nil, apperr.NotFound("TYPE_NOT_FOUND", "Категория не найдена или не активна", "type_id")
			}
			return nil, err
		}
		updates["type_id"] = *req.TypeID
	}
	if req.Name != nil && *req.Name != "" && *req.Name != item.Name {
		newTypeID := item.TypeID
		if v, ok := updates["type_id"]; ok {
			newTypeID = v.(uint)
		}
		if _, err := s.repo.ModelFindDuplicateInTypeExcludeID(ctx, newTypeID, *req.Name, id); err == nil {
			return nil, apperr.Conflict("ALREADY_EXISTS", "Модель с таким названием уже существует в этой категории")
		} else if !repository.IsRecordNotFound(err) {
			return nil, err
		}
		updates["name"] = *req.Name
	}
	if req.IsConsumable != nil {
		updates["is_consumable"] = *req.IsConsumable
		if *req.IsConsumable == false {
			updates["count"] = 0
		}
	}
	if req.Count != nil {
		isConsumable := item.Is_Consumable
		if v, ok := updates["is_consumable"]; ok {
			isConsumable = v.(bool)
		}
		if !isConsumable {
			return nil, apperr.Conflict("NOT_CONSUMABLE", "count можно менять только для расходников")
		}
		if *req.Count < 0 {
			return nil, apperr.BadRequest("VALIDATION_ERROR", "count must be >= 0", "count")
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
		cnt, err := s.repo.ModelCountActiveInstances(ctx, id)
		if err != nil {
			return nil, err
		}
		if cnt > 0 {
			return nil, apperr.Conflict("HAS_INSTANCES", "Нельзя удалить модель: к ней привязаны объекты оборудования")
		}
		updates["is_active"] = false
	} else if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := s.repo.ModelUpdateByID(ctx, id, updates); err != nil {
		return nil, err
	}
	// Если модель стала НЕ-расходником — пересчитываем count по активным экземплярам.
	// (для расходников count остаётся управляемым вручную).
	if req.IsConsumable != nil && *req.IsConsumable == false {
		_ = s.repo.ModelRecalculateCountForNonConsumable(ctx, id)
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "model",
		EntityID:   &item.ID,
		Activity:   "model_update",
		Type:       "models",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	out, err := s.repo.ModelFirstPreloadType(ctx, id)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateModels(ctx)
	datacache.InvalidateEquipment(ctx)
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func (s *Service) ModelDelete(ctx context.Context, c *Caller, id uint) error {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может удалять модели", actor.RoleInventoryManager); err != nil {
		return err
	}
	item, err := s.repo.ModelGetActivePreloadType(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("NOT_FOUND", "Модель не найдена", "id")
		}
		return err
	}
	cnt, err := s.repo.ModelCountActiveInstances(ctx, id)
	if err != nil {
		return err
	}
	if cnt > 0 {
		return apperr.Conflict("HAS_INSTANCES", "Нельзя удалить модель: к ней привязаны объекты оборудования")
	}
	if err := s.repo.ModelUpdateByID(ctx, id, map[string]interface{}{
		"is_active":  false,
		"updated_at": time.Now(),
	}); err != nil {
		return err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "model",
		EntityID:   &item.ID,
		Activity:   "model_delete",
		Type:       "models",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	datacache.InvalidateModels(ctx)
	datacache.InvalidateEquipment(ctx)
	return nil
}

package service

import (
	"context"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/datacache"
)

// --- Types (categories) ---

func (s *Service) TypeList(ctx context.Context) ([]ds.EquipmentCategory, *response.Meta, error) {
	key := datacache.KeyTypesList()
	cacheStatus := "miss"
	var items []ds.EquipmentCategory
	if hit, _ := datacache.GetJSON(ctx, key, &items); hit {
		cacheStatus = "hit"
	} else {
		var err error
		items, err = s.repo.TypesListActive(ctx)
		if err != nil {
			return nil, nil, err
		}
		_ = datacache.SetJSON(ctx, key, items, datacache.TTLTypes())
	}
	s.repo.HydrateImgURLs(ctx, items)
	return items, &response.Meta{Total: len(items), Cache: cacheStatus}, nil
}

func (s *Service) TypeGet(ctx context.Context, id uint) (*ds.EquipmentCategory, error) {
	item, err := s.repo.TypeGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Категория не найдена", "id")
		}
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, item)
	return item, nil
}

func (s *Service) TypeCreate(ctx context.Context, c *Caller, req *request.TypeCreateRequest) (*ds.EquipmentCategory, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может создавать категории", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	if _, err := s.repo.TypeFindByNameCI(ctx, req.Name); err == nil {
		return nil, apperr.Conflict("ALREADY_EXISTS", "Категория с таким названием уже существует")
	} else if !repository.IsRecordNotFound(err) {
		return nil, err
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
	if err := s.repo.TypeCreate(ctx, item); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "type",
		EntityID:   &item.ID,
		Activity:   "type_create",
		Type:       "types",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	datacache.InvalidateCatalog(ctx)
	s.repo.HydrateImgURLs(ctx, item)
	return item, nil
}

func (s *Service) TypeUpdate(ctx context.Context, c *Caller, id uint, req *request.TypeUpdateRequest) (*ds.EquipmentCategory, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может изменять категории", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	item, err := s.repo.TypeGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Категория не найдена", "id")
		}
		return nil, err
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Name != "" && req.Name != item.Name {
		if _, err := s.repo.TypeFindByNameCIExcludeID(ctx, req.Name, id); err == nil {
			return nil, apperr.Conflict("ALREADY_EXISTS", "Категория с таким названием уже существует")
		} else if !repository.IsRecordNotFound(err) {
			return nil, err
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
		cnt, err := s.repo.TypeCountActiveModels(ctx, id)
		if err != nil {
			return nil, err
		}
		if cnt > 0 {
			return nil, apperr.Conflict("HAS_MODELS", "Нельзя удалить категорию: к ней привязаны модели")
		}
		updates["is_active"] = false
	} else if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := s.repo.TypeUpdateByID(ctx, id, updates); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "type",
		EntityID:   &item.ID,
		Activity:   "type_update",
		Type:       "types",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	item2, err := s.repo.TypeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateCatalog(ctx)
	s.repo.HydrateImgURLs(ctx, item2)
	return item2, nil
}

func (s *Service) TypeDelete(ctx context.Context, c *Caller, id uint) error {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может удалять категории", actor.RoleInventoryManager); err != nil {
		return err
	}
	item, err := s.repo.TypeGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("NOT_FOUND", "Категория не найдена", "id")
		}
		return err
	}
	cnt, err := s.repo.TypeCountActiveModels(ctx, id)
	if err != nil {
		return err
	}
	if cnt > 0 {
		return apperr.Conflict("HAS_MODELS", "Нельзя удалить категорию: к ней привязаны модели")
	}
	if err := s.repo.TypeUpdateByID(ctx, id, map[string]interface{}{
		"is_active":  false,
		"updated_at": time.Now(),
	}); err != nil {
		return err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "type",
		EntityID:   &item.ID,
		Activity:   "type_delete",
		Type:       "types",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	datacache.InvalidateCatalog(ctx)
	return nil
}

func (s *Service) requireRole(c *Caller, forbiddenMsg string, roles ...string) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, roles...) {
		return apperr.Forbidden(forbiddenMsg)
	}
	return nil
}

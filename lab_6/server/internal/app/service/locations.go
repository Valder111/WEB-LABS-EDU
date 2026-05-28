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

func (s *Service) LocationList(ctx context.Context) ([]ds.Location, *response.Meta, error) {
	key := datacache.KeyLocationsList()
	cacheStatus := "miss"
	var items []ds.Location
	if hit, _ := datacache.GetJSON(ctx, key, &items); hit {
		cacheStatus = "hit"
	} else {
		var err error
		items, err = s.repo.LocationsListActive(ctx)
		if err != nil {
			return nil, nil, err
		}
		_ = datacache.SetJSON(ctx, key, items, datacache.TTLLocations())
	}
	return items, &response.Meta{Total: len(items), Cache: cacheStatus}, nil
}

func (s *Service) LocationGet(ctx context.Context, id uint) (*ds.Location, error) {
	item, err := s.repo.LocationGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Локация не найдена", "id")
		}
		return nil, err
	}
	return item, nil
}

func (s *Service) LocationCreate(ctx context.Context, c *Caller, req *request.LocationCreateRequest) (*ds.Location, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может создавать локации", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	if _, err := s.repo.LocationFindByNameCIActive(ctx, req.Name); err == nil {
		return nil, apperr.Conflict("ALREADY_EXISTS", "Локация с таким названием уже существует")
	} else if !repository.IsRecordNotFound(err) {
		return nil, err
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
	if err := s.repo.LocationCreate(ctx, item); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "location",
		EntityID:   &item.ID,
		Activity:   "location_create",
		Type:       "locations",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	datacache.InvalidateLocations(ctx)
	datacache.InvalidateEquipment(ctx)
	return item, nil
}

func (s *Service) LocationUpdate(ctx context.Context, c *Caller, id uint, req *request.LocationUpdateRequest) (*ds.Location, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может изменять локации", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	item, err := s.repo.LocationGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Локация не найдена", "id")
		}
		return nil, err
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Name != nil && *req.Name != "" && *req.Name != item.Name {
		if _, err := s.repo.LocationFindByNameCIActiveExcludeID(ctx, *req.Name, id); err == nil {
			return nil, apperr.Conflict("ALREADY_EXISTS", "Локация с таким названием уже существует")
		} else if !repository.IsRecordNotFound(err) {
			return nil, err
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
		cnt, err := s.repo.LocationCountActiveInstances(ctx, id)
		if err != nil {
			return nil, err
		}
		if cnt > 0 {
			return nil, apperr.Conflict("HAS_INSTANCES", "Нельзя удалить локацию: к ней привязано оборудование")
		}
		updates["is_active"] = false
	} else if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := s.repo.LocationUpdateByID(ctx, id, updates); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "location",
		EntityID:   &item.ID,
		Activity:   "location_update",
		Type:       "locations",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	out, err := s.repo.LocationFirst(ctx, id)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateLocations(ctx)
	datacache.InvalidateEquipment(ctx)
	return out, nil
}

func (s *Service) LocationDelete(ctx context.Context, c *Caller, id uint) error {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может удалять локации", actor.RoleInventoryManager); err != nil {
		return err
	}
	item, err := s.repo.LocationGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("NOT_FOUND", "Локация не найдена", "id")
		}
		return err
	}
	cnt, err := s.repo.LocationCountActiveInstances(ctx, id)
	if err != nil {
		return err
	}
	if cnt > 0 {
		return apperr.Conflict("HAS_INSTANCES", "Нельзя удалить локацию: к ней привязано оборудование")
	}
	if err := s.repo.LocationUpdateByID(ctx, id, map[string]interface{}{
		"is_active":  false,
		"updated_at": time.Now(),
	}); err != nil {
		return err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "location",
		EntityID:   &item.ID,
		Activity:   "location_delete",
		Type:       "locations",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	datacache.InvalidateLocations(ctx)
	datacache.InvalidateEquipment(ctx)
	return nil
}

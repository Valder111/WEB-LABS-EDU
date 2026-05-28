package service

import (
	"context"
	"strings"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/parseid"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/datacache"

	"github.com/google/uuid"
)

func (s *Service) EquipmentList(ctx context.Context, c *Caller, status, category, locationIDStr, search, includeInactiveRaw string) ([]ds.EquipmentInstance, *response.Meta, error) {
	if c == nil || c.ID == 0 {
		return nil, nil, apperr.Unauthorized("Не аутентифицирован")
	}
	includeInactive := strings.EqualFold(strings.TrimSpace(includeInactiveRaw), "true") || strings.TrimSpace(includeInactiveRaw) == "1"
	if includeInactive && !actor.HasRole(c.Role, actor.RoleAdmin) {
		return nil, nil, apperr.Forbidden("Только администратор может запрашивать неактивные экземпляры")
	}
	var locID *uint
	if locationIDStr != "" {
		id, err := parseid.Uint(locationIDStr)
		if err != nil {
			return nil, nil, apperr.BadRequest("INVALID_LOCATION_ID", "Некорректный location_id", "location_id")
		}
		locID = &id
	}
	key := datacache.KeyEquipmentList(status, category, locationIDStr, search, includeInactiveRaw)
	cacheStatus := "miss"
	var items []ds.EquipmentInstance
	if hit, _ := datacache.GetJSON(ctx, key, &items); hit {
		cacheStatus = "hit"
	} else {
		if err := s.repo.EquipmentListQuery(ctx, status, category, locID, search, includeInactive).Find(&items).Error; err != nil {
			return nil, nil, err
		}
		_ = datacache.SetJSON(ctx, key, items, datacache.TTLEquipment())
	}
	s.repo.HydrateImgURLs(ctx, items)
	return items, &response.Meta{Total: len(items), Cache: cacheStatus}, nil
}

func (s *Service) EquipmentGet(ctx context.Context, c *Caller, id uint) (*ds.EquipmentInstance, error) {
	var (
		item *ds.EquipmentInstance
		err  error
	)
	if c != nil && actor.HasRole(c.Role, actor.RoleAdmin) {
		item, err = s.repo.EquipmentFirstPreload(ctx, id)
	} else {
		item, err = s.repo.EquipmentGetActivePreload(ctx, id)
	}
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Оборудование не найдено", "id")
		}
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, item)
	return item, nil
}

func (s *Service) EquipmentCreate(ctx context.Context, c *Caller, req *request.EquipmentCreateRequest) (*ds.EquipmentInstance, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleInventoryManager) {
		return nil, apperr.Forbidden("Только заведующий инвентарём или администратор может добавлять оборудование")
	}
	model, err := s.repo.ModelGetActive(ctx, req.ModelID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.BadRequest("MODEL_NOT_FOUND", "Модель не найдена или не активна", "model_id")
		}
		return nil, err
	}
	if model.Is_Consumable {
		return nil, apperr.BadRequest("MODEL_IS_CONSUMABLE", "Экземпляр нельзя создать по модели расходного материала", "model_id")
	}
	if req.LocationID != nil {
		if _, err := s.repo.LocationGetActive(ctx, *req.LocationID); err != nil {
			if repository.IsRecordNotFound(err) {
				return nil, apperr.BadRequest("LOCATION_NOT_FOUND", "Локация не найдена или не активна", "location_id")
			}
			return nil, err
		}
	}
	now := time.Now()
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	instance := &ds.EquipmentInstance{
		ModelID:       req.ModelID,
		LocationID:    req.LocationID,
		InventNumber:  req.InventNumber,
		FactoryNumber: strings.TrimSpace(req.FactoryNumber),
		Status:        "active",
		Name:          req.Name,
		Description:   req.Description,
		QRToken:       uuid.New(),
		Img:           req.Img,
		Comment:       req.Comment,
		IsActive:      isActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if req.Status != "" {
		instance.Status = req.Status
	}
	if err := s.repo.EquipmentCreate(ctx, instance); err != nil {
		return nil, err
	}
	qrKey, err := s.generateAndStoreEquipmentQR(ctx, instance.ID)
	if err != nil {
		return nil, err
	}
	if qrKey != "" {
		if err := s.repo.EquipmentUpdateByID(ctx, instance.ID, map[string]interface{}{"qr_img": qrKey}); err != nil {
			return nil, err
		}
	}
	// Автоподсчёт count для НЕ-расходников: count = число активных экземпляров.
	_ = s.repo.ModelRecalculateCountForNonConsumable(ctx, model.ID)

	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "equipment_instance",
		EntityID:   &instance.ID,
		ModelID:    &instance.ModelID,
		InstanceID: &instance.ID,
		ToLocationID: func() *uint {
			if instance.LocationID == nil {
				return nil
			}
			v := *instance.LocationID
			return &v
		}(),
		ToStatus: func() *string {
			v := instance.Status
			return &v
		}(),
		Activity:  "equipment_create",
		Type:      "equipment",
		Comment:   c.Username,
		CreatedAt: time.Now(),
	})
	out, err := s.repo.EquipmentFirstPreload(ctx, instance.ID)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateEquipment(ctx)
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func (s *Service) EquipmentUpdate(ctx context.Context, c *Caller, id uint, req *request.EquipmentUpdateRequest) (*ds.EquipmentInstance, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleLaborant, actor.RoleInventoryManager) {
		return nil, apperr.Forbidden("Недостаточно прав")
	}
	prev, err := s.repo.EquipmentFirstActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Оборудование не найдено", "id")
		}
		return nil, err
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	var (
		newLocationID   *uint
		locationChanged bool
		statusChanged   bool
		newStatus       string
	)
	if req.LocationID != nil {
		if *req.LocationID != 0 {
			if _, err := s.repo.LocationGetActive(ctx, *req.LocationID); err != nil {
				if repository.IsRecordNotFound(err) {
					return nil, apperr.BadRequest("LOCATION_NOT_FOUND", "Локация не найдена или не активна", "location_id")
				}
				return nil, err
			}
			updates["location_id"] = *req.LocationID
			newLocationID = req.LocationID
			locationChanged = (prev.LocationID == nil) || (*prev.LocationID != *req.LocationID)
		} else {
			updates["location_id"] = nil
			newLocationID = nil
			locationChanged = prev.LocationID != nil
		}
	}
	if req.Status != "" {
		updates["status"] = req.Status
		newStatus = req.Status
		statusChanged = prev.Status != req.Status
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.FactoryNumber != nil {
		updates["factory_number"] = strings.TrimSpace(*req.FactoryNumber)
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Img != nil {
		updates["img"] = *req.Img
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}
	if req.IsActive != nil {
		if c.Role == actor.RoleLaborant && *req.IsActive == false {
			return nil, apperr.Forbidden("Лаборант не может деактивировать оборудование")
		}
		updates["is_active"] = *req.IsActive
	}
	if err := s.repo.EquipmentUpdateByID(ctx, id, updates); err != nil {
		return nil, err
	}
	// Количество у нерасходимой модели = число активных экземпляров (см. deactivate через DELETE).
	_ = s.repo.ModelRecalculateCountForNonConsumable(ctx, prev.ModelID)
	// Богатый аудит: отдельно логируем смену локации/статуса (если были).
	if locationChanged {
		_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
			UserID:         &c.ID,
			EntityType:     "equipment_instance",
			EntityID:       &id,
			ModelID:        &prev.ModelID,
			InstanceID:     &id,
			FromLocationID: prev.LocationID,
			ToLocationID:   newLocationID,
			Activity:       "equipment_location_change",
			Type:           "equipment",
			Comment:        c.Username,
			CreatedAt:      time.Now(),
		})
	}
	if statusChanged {
		from := prev.Status
		to := newStatus
		_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
			UserID:     &c.ID,
			EntityType: "equipment_instance",
			EntityID:   &id,
			ModelID:    &prev.ModelID,
			InstanceID: &id,
			FromStatus: &from,
			ToStatus:   &to,
			Activity:   "equipment_status_change",
			Type:       "equipment",
			Comment:    c.Username,
			CreatedAt:  time.Now(),
		})
	}
	if !locationChanged && !statusChanged {
		_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
			UserID:     &c.ID,
			EntityType: "equipment_instance",
			EntityID:   &id,
			ModelID:    &prev.ModelID,
			InstanceID: &id,
			Activity:   "equipment_update",
			Type:       "equipment",
			Comment:    c.Username,
			CreatedAt:  time.Now(),
		})
	}
	out, err := s.repo.EquipmentFirstPreload(ctx, id)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateEquipment(ctx)
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func (s *Service) EquipmentDelete(ctx context.Context, c *Caller, id uint) error {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может удалять оборудование", actor.RoleInventoryManager); err != nil {
		return err
	}
	prev, err := s.repo.EquipmentFirstActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("NOT_FOUND", "Оборудование не найдено", "id")
		}
		return err
	}
	if err := s.repo.EquipmentUpdateByID(ctx, id, map[string]interface{}{
		"is_active":  false,
		"updated_at": time.Now(),
	}); err != nil {
		return err
	}
	// Автоподсчёт count для НЕ-расходников.
	_ = s.repo.ModelRecalculateCountForNonConsumable(ctx, prev.ModelID)

	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &c.ID,
		EntityType: "equipment_instance",
		EntityID:   &id,
		ModelID:    &prev.ModelID,
		InstanceID: &id,
		Activity:   "equipment_delete",
		Type:       "equipment",
		Comment:    c.Username,
		CreatedAt:  time.Now(),
	})
	datacache.InvalidateEquipment(ctx)
	return nil
}

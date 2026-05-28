package repository

import (
	"context"
	"errors"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

func (r *Repository) WriteOffList(ctx context.Context, limit, offset int) ([]ds.WriteOff, int64, error) {
	query := r.DB.WithContext(ctx).Model(&ds.WriteOff{}).
		Preload("Item").
		Preload("Item.Model").
		Preload("Item.Model.Type").
		Preload("Model").
		Preload("Model.Type").
		Preload("AuthorizedBy").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	var items []ds.WriteOff
	if err := query.Find(&items).Error; err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.DB.WithContext(ctx).Model(&ds.WriteOff{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *Repository) WriteOffGetByID(ctx context.Context, id uint) (*ds.WriteOff, error) {
	var item ds.WriteOff
	if err := r.DB.WithContext(ctx).
		Preload("Item").
		Preload("Item.Model").
		Preload("Item.Model.Type").
		Preload("Model").
		Preload("Model.Type").
		Preload("AuthorizedBy").
		First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) WriteOffFindByActNumber(ctx context.Context, act string) (*ds.WriteOff, error) {
	var actExists ds.WriteOff
	if err := r.DB.WithContext(ctx).Where("act_number = ?", act).First(&actExists).Error; err != nil {
		return nil, err
	}
	return &actExists, nil
}

// WriteOffCreateInTx выполняет списание в одной транзакции.
func (r *Repository) WriteOffCreateInTx(ctx context.Context, actorID uint, actorUsername string, req *request.WriteOffCreateRequest) (*ds.WriteOff, error) {
	if _, err := r.WriteOffFindByActNumber(ctx, req.ActNumber); err == nil {
		return nil, apperr.Conflict("ALREADY_EXISTS", "Акт с таким номером уже существует")
	} else if !IsRecordNotFound(err) {
		return nil, err
	}

	now := time.Now()
	var created *ds.WriteOff

	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var model ds.EquipmentModel
		modelID := uint(0)

		if req.ItemID != nil {
			var inst ds.EquipmentInstance
			if err := tx.Where("id = ? AND is_active = ?", *req.ItemID, true).First(&inst).Error; err != nil {
				if IsRecordNotFound(err) {
					return apperr.NotFound("EQUIPMENT_NOT_FOUND", "Оборудование не найдено или уже списано", "item_id")
				}
				return err
			}
			modelID = inst.ModelID
			if req.ModelID != nil && inst.ModelID != *req.ModelID {
				return apperr.BadRequest("MODEL_MISMATCH", "item_id не принадлежит указанной модели", "model_id")
			}
			if req.Quantity != 1 {
				return apperr.BadRequest("VALIDATION_ERROR", "quantity должен быть 1 для списания экземпляра", "quantity")
			}
			if err := tx.Model(&inst).Updates(map[string]interface{}{
				"status":     "written_off",
				"is_active":  false,
				"updated_at": now,
			}).Error; err != nil {
				return err
			}
		} else {
			modelID = *req.ModelID
		}

		if err := tx.Where("id = ? AND is_active = ?", modelID, true).First(&model).Error; err != nil {
			if IsRecordNotFound(err) {
				return apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена или не активна", "model_id")
			}
			return err
		}

		if req.ItemID == nil {
			if !model.Is_Consumable {
				return apperr.Conflict("NOT_CONSUMABLE", "Эта модель не является расходником; для неё нужно списывать конкретный экземпляр")
			}
			if model.Count < req.Quantity {
				return apperr.Conflict("NOT_ENOUGH", "Недостаточно расходников на складе")
			}
			if err := tx.Model(&model).Updates(map[string]interface{}{
				"count":      model.Count - req.Quantity,
				"updated_at": now,
			}).Error; err != nil {
				return err
			}
		}

		w := ds.WriteOff{
			ItemID:         req.ItemID,
			ModelID:        modelID,
			AuthorizedByID: actorID,
			Name:           req.Name,
			Reason:         req.Reason,
			ActNumber:      req.ActNumber,
			Quantity:       req.Quantity,
			Comment:        req.Comment,
			CreatedAt:      now,
		}
		if err := tx.Create(&w).Error; err != nil {
			return err
		}
		created = &w

		_ = tx.Create(&ds.ActivityLog{
			UserID:     &actorID,
			EntityType: "writeoff",
			EntityID:   &w.ID,
			Activity:   "writeoff_create",
			Type:       "writeoffs",
			Comment:    actorUsername,
			CreatedAt:  time.Now(),
		}).Error

		return nil
	})
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return nil, err
		}
		return nil, err
	}

	_ = r.DB.WithContext(ctx).
		Preload("Item").
		Preload("Item.Model").
		Preload("Item.Model.Type").
		Preload("Model").
		Preload("Model.Type").
		Preload("AuthorizedBy").
		First(created, created.ID)

	return created, nil
}

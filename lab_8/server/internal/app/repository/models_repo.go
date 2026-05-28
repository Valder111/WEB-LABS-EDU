package repository

import (
	"context"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

func (r *Repository) ModelsQueryActive(ctx context.Context, typeID *uint, consumable *bool) *gorm.DB {
	q := r.DB.WithContext(ctx).Model(&ds.EquipmentModel{}).
		Where("equipment_models.is_active = ?", true).
		Preload("Type").
		Order("equipment_models.created_at DESC")
	if typeID != nil {
		q = q.Where("type_id = ?", *typeID)
	}
	if consumable != nil {
		q = q.Where("is_consumable = ?", *consumable)
	}
	return q
}

func (r *Repository) ModelGetActivePreloadType(ctx context.Context, id uint) (*ds.EquipmentModel, error) {
	var item ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Preload("Type").Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) ModelFindDuplicateInType(ctx context.Context, typeID uint, name string) (*ds.EquipmentModel, error) {
	var exists ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Where("type_id = ? AND lower(name) = lower(?)", typeID, name).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) ModelFindDuplicateInTypeExcludeID(ctx context.Context, typeID uint, name string, excludeID uint) (*ds.EquipmentModel, error) {
	var exists ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Where("type_id = ? AND lower(name) = lower(?) AND id <> ?", typeID, name, excludeID).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) ModelCreate(ctx context.Context, item *ds.EquipmentModel) error {
	return r.DB.WithContext(ctx).Create(item).Error
}

func (r *Repository) ModelUpdateByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.EquipmentModel{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) ModelCountActiveInstances(ctx context.Context, modelID uint) (int64, error) {
	var cnt int64
	if err := r.DB.WithContext(ctx).Model(&ds.EquipmentInstance{}).Where("model_id = ? AND is_active = ?", modelID, true).Count(&cnt).Error; err != nil {
		return 0, err
	}
	return cnt, nil
}

// ModelRecalculateCountForNonConsumable обновляет поле count у НЕ-расходника
// по количеству активных экземпляров (equipment_instances) этой модели.
// Для расходников (is_consumable=true) ничего не делает.
func (r *Repository) ModelRecalculateCountForNonConsumable(ctx context.Context, modelID uint) error {
	var m ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Select("id", "is_consumable").First(&m, modelID).Error; err != nil {
		return err
	}
	if m.Is_Consumable {
		return nil
	}
	var cnt int64
	if err := r.DB.WithContext(ctx).Model(&ds.EquipmentInstance{}).
		Where("model_id = ? AND is_active = ?", modelID, true).
		Count(&cnt).Error; err != nil {
		return err
	}
	return r.DB.WithContext(ctx).Model(&ds.EquipmentModel{}).Where("id = ?", modelID).Update("count", int(cnt)).Error
}

func (r *Repository) ModelFirstPreloadType(ctx context.Context, id uint) (*ds.EquipmentModel, error) {
	var item ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Preload("Type").First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

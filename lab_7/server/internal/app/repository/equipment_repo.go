package repository

import (
	"context"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

func (r *Repository) EquipmentListQuery(ctx context.Context, status, category string, locationID *uint, search string, includeInactive bool) *gorm.DB {
	q := r.DB.WithContext(ctx).Model(&ds.EquipmentInstance{}).
		Preload("Model").
		Preload("Model.Type").
		Preload("Location")
	if !includeInactive {
		q = q.Where("equipment_instances.is_active = ?", true)
	}
	if status != "" {
		q = q.Where("equipment_instances.status = ?", status)
	}
	if category != "" {
		q = q.Joins("JOIN equipment_models em ON em.id = equipment_instances.model_id").
			Joins("JOIN equipment_categories ec ON ec.id = em.type_id").
			Where("ec.name ILIKE ?", "%"+category+"%")
	}
	if locationID != nil {
		q = q.Where("equipment_instances.location_id = ?", *locationID)
	}
	if search != "" {
		q = q.Joins("JOIN equipment_models em ON em.id = equipment_instances.model_id").
			Where("em.name ILIKE ?", "%"+search+"%")
	}
	return q.Order("equipment_instances.created_at DESC")
}

func (r *Repository) EquipmentGetActivePreload(ctx context.Context, id uint) (*ds.EquipmentInstance, error) {
	var item ds.EquipmentInstance
	if err := r.DB.WithContext(ctx).
		Preload("Model").
		Preload("Model.Type").
		Preload("Location").
		Where("id = ? AND is_active = ?", id, true).
		First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) ModelGetActive(ctx context.Context, id uint) (*ds.EquipmentModel, error) {
	var model ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *Repository) EquipmentCreate(ctx context.Context, inst *ds.EquipmentInstance) error {
	return r.DB.WithContext(ctx).Create(inst).Error
}

func (r *Repository) EquipmentUpdateByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.EquipmentInstance{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) EquipmentFirstPreload(ctx context.Context, id uint) (*ds.EquipmentInstance, error) {
	var instance ds.EquipmentInstance
	if err := r.DB.WithContext(ctx).
		Preload("Model").
		Preload("Model.Type").
		Preload("Location").
		First(&instance, id).Error; err != nil {
		return nil, err
	}
	return &instance, nil
}

func (r *Repository) EquipmentFirstActive(ctx context.Context, id uint) (*ds.EquipmentInstance, error) {
	var instance ds.EquipmentInstance
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&instance).Error; err != nil {
		return nil, err
	}
	return &instance, nil
}

func (r *Repository) EquipmentListActiveByModel(ctx context.Context, modelID uint) ([]ds.EquipmentInstance, error) {
	var items []ds.EquipmentInstance
	err := r.DB.WithContext(ctx).
		Where("model_id = ? AND is_active = ?", modelID, true).
		Order("invent_number ASC").
		Find(&items).Error
	return items, err
}

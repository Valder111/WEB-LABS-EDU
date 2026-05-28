package repository

import (
	"context"

	"invent-web-app/internal/app/ds"
)

func (r *Repository) TypesListActive(ctx context.Context) ([]ds.EquipmentCategory, error) {
	var items []ds.EquipmentCategory
	if err := r.DB.WithContext(ctx).
		Where("is_active = ?", true).
		Order("created_at DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) TypeGetActive(ctx context.Context, id uint) (*ds.EquipmentCategory, error) {
	var item ds.EquipmentCategory
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) TypeFindByNameCI(ctx context.Context, name string) (*ds.EquipmentCategory, error) {
	var exists ds.EquipmentCategory
	if err := r.DB.WithContext(ctx).Where("lower(name) = lower(?)", name).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) TypeFindByNameCIExcludeID(ctx context.Context, name string, excludeID uint) (*ds.EquipmentCategory, error) {
	var exists ds.EquipmentCategory
	if err := r.DB.WithContext(ctx).Where("lower(name) = lower(?) AND id <> ?", name, excludeID).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) TypeCreate(ctx context.Context, item *ds.EquipmentCategory) error {
	return r.DB.WithContext(ctx).Create(item).Error
}

func (r *Repository) TypeUpdateByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.EquipmentCategory{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) TypeCountActiveModels(ctx context.Context, typeID uint) (int64, error) {
	var cnt int64
	if err := r.DB.WithContext(ctx).Model(&ds.EquipmentModel{}).Where("type_id = ? AND is_active = ?", typeID, true).Count(&cnt).Error; err != nil {
		return 0, err
	}
	return cnt, nil
}

func (r *Repository) ActivityLogCreate(ctx context.Context, log *ds.ActivityLog) error {
	return r.DB.WithContext(ctx).Create(log).Error
}

func (r *Repository) TypeByID(ctx context.Context, id uint) (*ds.EquipmentCategory, error) {
	var item ds.EquipmentCategory
	if err := r.DB.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

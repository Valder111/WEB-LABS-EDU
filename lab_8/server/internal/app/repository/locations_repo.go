package repository

import (
	"context"

	"invent-web-app/internal/app/ds"
)

func (r *Repository) LocationsListActive(ctx context.Context) ([]ds.Location, error) {
	var items []ds.Location
	if err := r.DB.WithContext(ctx).Where("is_active = ?", true).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) LocationGetActive(ctx context.Context, id uint) (*ds.Location, error) {
	var item ds.Location
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) LocationFindByNameCIActive(ctx context.Context, name string) (*ds.Location, error) {
	var exists ds.Location
	if err := r.DB.WithContext(ctx).Where("lower(name) = lower(?) AND is_active = ?", name, true).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) LocationFindByNameCIActiveExcludeID(ctx context.Context, name string, excludeID uint) (*ds.Location, error) {
	var exists ds.Location
	if err := r.DB.WithContext(ctx).Where("lower(name) = lower(?) AND id <> ? AND is_active = ?", name, excludeID, true).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) LocationCreate(ctx context.Context, item *ds.Location) error {
	return r.DB.WithContext(ctx).Create(item).Error
}

func (r *Repository) LocationUpdateByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.Location{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) LocationCountActiveInstances(ctx context.Context, locationID uint) (int64, error) {
	var cnt int64
	if err := r.DB.WithContext(ctx).Model(&ds.EquipmentInstance{}).Where("location_id = ? AND is_active = ?", locationID, true).Count(&cnt).Error; err != nil {
		return 0, err
	}
	return cnt, nil
}

func (r *Repository) LocationFirst(ctx context.Context, id uint) (*ds.Location, error) {
	var item ds.Location
	if err := r.DB.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

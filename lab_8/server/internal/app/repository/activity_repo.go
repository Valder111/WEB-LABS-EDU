package repository

import (
	"context"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm/clause"
)

func (r *Repository) ActivityFind(ctx context.Context, limit, offset int, aType string) ([]ds.ActivityLog, int64, error) {
	query := r.DB.WithContext(ctx).Model(&ds.ActivityLog{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)
	if aType != "" {
		query = query.Where(clause.Eq{
			Column: clause.Column{Name: "type"},
			Value:  aType,
		})
	}
	var activities []ds.ActivityLog
	if err := query.Find(&activities).Error; err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.DB.WithContext(ctx).Model(&ds.ActivityLog{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	return activities, total, nil
}

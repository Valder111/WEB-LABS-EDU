package repository

import (
	"context"
)

func (r *Repository) ReportEquipmentByStatus(ctx context.Context) ([]struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}, error) {
	var results []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	err := r.DB.WithContext(ctx).Table("equipment_instances ei").
		Select("ei.status as status, COUNT(*) as count").
		Where("ei.is_active = ?", true).
		Group("ei.status").
		Order("ei.status").
		Scan(&results).Error
	return results, err
}

func (r *Repository) ReportLaborantLoad(ctx context.Context) ([]struct {
	UserID         uint   `json:"user_id"`
	Username       string `json:"username"`
	DoneCount      int    `json:"done_count"`
	CancelledCount int    `json:"cancelled_count"`
}, error) {
	var results []struct {
		UserID         uint   `json:"user_id"`
		Username       string `json:"username"`
		DoneCount      int    `json:"done_count"`
		CancelledCount int    `json:"cancelled_count"`
	}
	err := r.DB.WithContext(ctx).Table("tickets t").
		Select("u.id as user_id, u.username, "+
			"COUNT(CASE WHEN t.status = 'done' THEN 1 END) as done_count, "+
			"COUNT(CASE WHEN t.status = 'cancelled' THEN 1 END) as cancelled_count").
		Joins("JOIN users u ON u.id = t.laborant_id").
		Where("t.is_active = ?", true).
		Where("u.role IN ?", []string{"laborant", "admin"}).
		Group("u.id, u.username").
		Order("done_count DESC").
		Scan(&results).Error
	return results, err
}

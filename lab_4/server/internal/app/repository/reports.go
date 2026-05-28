package repository

import (
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// ReportEquipmentStatus
// @Summary Отчёт: количество оборудования по статусам
// @Tags Reports
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/reports/equipment-status [get]
func (r *Repository) ReportEquipmentStatus(ctx *gin.Context) {
	// Запрос: группировка по статусам с подсчётом
	var results []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}

	err := r.DB.Table("equipment_instances ei").
		Select("ei.status as status, COUNT(*) as count").
		Where("ei.is_active = ?", true).
		Group("ei.status").
		Order("ei.status").
		Scan(&results).Error

	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{
		"report_type": "equipment_by_status",
		"data":        results,
	}, nil)
}

// ReportLaborantLoad
// @Summary Отчёт: нагрузка лаборантов (завершённые заявки)
// @Tags Reports
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/reports/laborant-load [get]
func (r *Repository) ReportLaborantLoad(ctx *gin.Context) {
	var results []struct {
		UserID         uint   `json:"user_id"`
		Username       string `json:"username"`
		DoneCount      int    `json:"done_count"`
		CancelledCount int    `json:"cancelled_count"`
	}

	err := r.DB.Table("tickets t").
		Select("u.id as user_id, u.username, "+
			"COUNT(CASE WHEN t.status = 'done' THEN 1 END) as done_count, "+
			"COUNT(CASE WHEN t.status = 'cancelled' THEN 1 END) as cancelled_count").
		Joins("JOIN users u ON u.id = t.laborant_id").
		Where("t.is_active = ?", true).
		Where("u.role IN ?", []string{"laborant", "admin"}).
		Group("u.id, u.username").
		Order("done_count DESC").
		Scan(&results).Error

	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	response.OK(ctx, gin.H{
		"report_type": "laborant_workload",
		"data":        results,
	}, nil)
}

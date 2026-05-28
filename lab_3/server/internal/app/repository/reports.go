package repository

import (
	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// ReportEquipmentStatus
// @Summary Отчёт: количество оборудования по статусам
// @Tags Reports
// @Success 200 {object} response.Response
// @Router /api/reports/equipment-status [get]
func (r *Repository) ReportEquipmentStatus(ctx *gin.Context) {
	// Запрос: группировка по статусам с подсчётом
	// Используется сырой SQL для агрегации (НЕ НАДО GROUP BY, это ошибка)
	var results []struct {
		StatusID   int    `json:"status_id"`
		StatusCode string `json:"status_code"`
		StatusName string `json:"status_name"`
		Count      int    `json:"count"`
	}

	err := r.DB.Table("equipment_instances ei").
		Select("es.id as status_id, es.code as status_code, es.name as status_name, COUNT(*) as count").
		Joins("JOIN equipment_statuses es ON es.id = ei.status_id").
		Where("ei.is_active = ?", true).
		Group("es.id, es.code, es.name").
		Order("es.sort_order").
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
// @Success 200 {object} response.Response
// @Router /api/reports/laborant-load [get]
func (r *Repository) ReportLaborantLoad(ctx *gin.Context) {
	var results []struct {
		UserID         int    `json:"user_id"`
		Username       string `json:"username"`
		CompletedCount int    `json:"completed_count"`
		RejectedCount  int    `json:"rejected_count"`
	}

	// Запрос: считаем завершённые и отклонённые заявки по лаборантам
	// Только заявки со статусом completed/rejected и назначенным модератором
	err := r.DB.Table("tickets t").
		Select("u.id as user_id, u.username, "+
			"COUNT(CASE WHEN ts.code = 'completed' THEN 1 END) as completed_count, "+
			"COUNT(CASE WHEN ts.code = 'rejected' THEN 1 END) as rejected_count").
		Joins("JOIN users u ON u.id = t.moderator_id").
		Joins("JOIN ticket_statuses ts ON ts.id = t.status_id").
		Where("u.role IN ? AND t.status_id IN (SELECT id FROM ticket_statuses WHERE code IN ('completed', 'rejected'))", []string{"laborant", "admin"}).
		Group("u.id, u.username").
		Order("completed_count DESC").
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

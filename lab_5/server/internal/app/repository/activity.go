package repository

import (
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

// ActivityList
// @Summary Список действий (аудит)
// @Tags Activity
// @Security BearerAuth
// @Param limit query int false "Лимит записей" default(50)
// @Param offset query int false "Смещение" default(0)
// @Param type query string false "Фильтр по типу"
// @Success 200 {object} response.Response
// @Router /api/activity [get]
func (r *Repository) ActivityList(ctx *gin.Context) {
	// Парсинг пагинации
	limit := 50
	offset := 0
	if l := ctx.Query("limit"); l != "" {
		if _, err := parseID(l); err == nil {
			limit, _ = parseID(l)
		}
	}
	if o := ctx.Query("offset"); o != "" {
		if _, err := parseID(o); err == nil {
			offset, _ = parseID(o)
		}
	}

	aType := ctx.Query("type")

	// Базовый запрос
	query := r.DB.Model(&ds.ActivityLog{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	// Применяем фильтр
	if aType != "" {
		query = query.Where(clause.Eq{
			Column: clause.Column{Name: "type"},
			Value:  aType,
		})
	}

	// Выполняем запрос
	var activities []ds.ActivityLog
	if err := query.Find(&activities).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Считаем общее количество (для пагинации)
	var total int64
	r.DB.Model(&ds.ActivityLog{}).Count(&total)

	// Возвращаем ответ
	response.OK(ctx, activities, &response.Meta{
		Total: int(total),
		Limit: limit,
		Page:  offset/limit + 1,
	})
}

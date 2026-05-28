package repository

import (
	"time"

	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// HealthCheck
// @Summary Проверка работоспособности сервиса
// @Tags System
// @Success 200 {object} response.Response
// @Router /api/health [get]
func (r *Repository) HealthCheck(ctx *gin.Context) {
	// Проверяем подключение к БД
	db, err := r.DB.DB()
	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	if err := db.Ping(); err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Возвращение статуса OK с базовой информацией
	// ВЕРСИЯ СЕРВИСА ДИНАМИЧЕСКАЯ ПЕРЕРАБОТКА НЕОБХОДИМА!!!
	response.OK(ctx, gin.H{
		"status":    "ok",
		"service":   "invent-web-app",
		"version":   "1.0.0",
		"timestamp": time.Now().Format(time.RFC3339),
		"database":  "connected",
	}, nil)
}

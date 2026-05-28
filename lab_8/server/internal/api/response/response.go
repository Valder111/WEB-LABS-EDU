package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *Error      `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"` // валидация полей
}

type Meta struct {
	Page       int     `json:"page,omitempty"`
	Limit      int     `json:"limit,omitempty"`
	Total      int     `json:"total,omitempty"`
	Calculated float64 `json:"calculated,omitempty"` // для вычисляемых полей
	// Cache — источник данных для GET: hit (Redis) или miss (БД).
	Cache string `json:"cache,omitempty"`
}

// для всех эндпоинтов
func JSON(ctx *gin.Context, code int, success bool, data interface{}, err *Error, meta *Meta) {
	ctx.JSON(code, Response{
		Success: success,
		Data:    data,
		Error:   err,
		Meta:    meta,
	})
}

// OK — успешный ответ с данными
func OK(ctx *gin.Context, data interface{}, meta *Meta) {
	JSON(ctx, http.StatusOK, true, data, nil, meta)
}

// Created — ресурс создан
func Created(ctx *gin.Context, data interface{}) {
	JSON(ctx, http.StatusCreated, true, data, nil, nil)
}

// BadRequest — ошибка валидации
func BadRequest(ctx *gin.Context, code, message, field string) {
	JSON(ctx, http.StatusBadRequest, false, nil, &Error{
		Code:    code,
		Message: message,
		Field:   field,
	}, nil)
}

// NotFound — ресурс не найден
func NotFound(ctx *gin.Context, code, message, field string) {
	JSON(ctx, http.StatusNotFound, false, nil, &Error{
		Code:    code,
		Message: message,
		Field:   field,
	}, nil)
}

// Forbidden — нет прав
func Forbidden(ctx *gin.Context, message string) {
	JSON(ctx, http.StatusForbidden, false, nil, &Error{
		Code:    "FORBIDDEN",
		Message: message,
	}, nil)
}

// Unauthorized — не аутентифицирован
func Unauthorized(ctx *gin.Context, message string) {
	JSON(ctx, http.StatusUnauthorized, false, nil, &Error{
		Code:    "UNAUTHORIZED",
		Message: message,
	}, nil)
}

// Conflict — бизнес-логика не позволяет выполнить действие
func Conflict(ctx *gin.Context, code, message string) {
	JSON(ctx, http.StatusConflict, false, nil, &Error{
		Code:    code,
		Message: message,
	}, nil)
}

// InternalError — серверная ошибка
func InternalError(ctx *gin.Context, err error) {
	if err != nil {
		logrus.WithError(err).Error("internal error")
	}
	JSON(ctx, http.StatusInternalServerError, false, nil, &Error{
		Code:    "INTERNAL_ERROR",
		Message: "Внутренняя ошибка сервера",
	}, nil)
}

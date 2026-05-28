package rest

import (
	"errors"
	"net/http"
	"strings"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/parseid"
	"invent-web-app/internal/app/service"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
)

// caller извлекает текущего пользователя из контекста запроса для передачи в service.
func caller(ctx *gin.Context) *service.Caller {
	a := actor.Get(ctx)
	if a == nil {
		return nil
	}
	return &service.Caller{ID: a.ID, Username: a.Username, Role: a.Role}
}

// bearerOrCookieToken достаёт JWT из заголовка Authorization или из cookie access_token.
func bearerOrCookieToken(ctx *gin.Context) string {
	if authHeader := ctx.GetHeader("Authorization"); strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if v, err := ctx.Cookie("access_token"); err == nil {
		return v
	}
	return ""
}

// writeAppError единая точка отдачи ошибок наружу. Для *apperr.Error мапит на нужный
// HTTP-статус через response.*; для прочих ошибок отдаёт 500
func writeAppError(ctx *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		switch ae.Status {
		case http.StatusBadRequest:
			response.BadRequest(ctx, ae.Code, ae.Message, ae.Field)
		case http.StatusUnauthorized:
			response.Unauthorized(ctx, ae.Message)
		case http.StatusForbidden:
			response.Forbidden(ctx, ae.Message)
		case http.StatusNotFound:
			response.NotFound(ctx, ae.Code, ae.Message, ae.Field)
		case http.StatusConflict:
			response.Conflict(ctx, ae.Code, ae.Message)
		default:
			response.JSON(ctx, ae.Status, false, nil, &response.Error{Code: ae.Code, Message: ae.Message, Field: ae.Field}, nil)
		}
		return true
	}
	response.InternalError(ctx, err)
	return true
}

// setCacheHeader пробрасывает статус кэша в X-Cache для клиента.
func setCacheHeader(ctx *gin.Context, meta *response.Meta) {
	if meta == nil || meta.Cache == "" {
		return
	}
	switch meta.Cache {
	case "hit", "miss":
		ctx.Header("X-Cache", strings.ToUpper(meta.Cache))
	default:
		ctx.Header("X-Cache", meta.Cache)
	}
}

// parseIDParam читает path-параметр и валидирует его как положительный uint.
// Возвращает (0, false) и сразу пишет 400, если значение некорректно.
func parseIDParam(ctx *gin.Context, name string) (uint, bool) {
	id, err := parseid.Uint(ctx.Param(name))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", name)
		return 0, false
	}
	return id, true
}

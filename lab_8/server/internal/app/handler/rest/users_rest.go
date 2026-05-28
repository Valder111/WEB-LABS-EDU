package rest

import (
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
)

// UserCreate — создать пользователя (только администратор).
// @Summary Создать пользователя (админ; закрытая платформа)
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param user body request.UserCreateRequest true "Данные нового пользователя"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/users [post]
func (h *REST) UserCreate(c *gin.Context) {
	var req request.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	u, err := h.svc.UserCreateByAdmin(c.Request.Context(), caller(c), &req)
	if writeAppError(c, err) {
		return
	}
	response.Created(c, u)
}

// UserAuth — аутентификация (JWT + Redis-сессия + cookie).
// @Summary Аутентификация (JWT + Redis session + cookie)
// @Tags Users
// @Accept json
// @Produce json
// @Param credentials body request.UserAuthRequest true "login (email или username) + password"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 401 {object} response.Error
// @Router /api/users/auth [post]
func (h *REST) UserAuth(c *gin.Context) {
	var req request.UserAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	sess, err := h.svc.UserAuth(c.Request.Context(), &req)
	if writeAppError(c, err) {
		return
	}
	actor.SetAccessCookie(c, sess.Token, sess.ExpiresAt)
	response.OK(c, gin.H{
		"user_id": sess.UserID, "username": sess.Username, "email": sess.Email, "role": sess.Role,
		"expires_at": sess.ExpiresAt.Format(time.RFC3339),
	}, nil)
}

// UserLogout — деавторизация.
// @Summary Деавторизация (удаление Redis-сессии + очистка cookie)
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/users/logout [post]
func (h *REST) UserLogout(c *gin.Context) {
	h.svc.UserLogout(c.Request.Context(), bearerOrCookieToken(c))
	actor.ClearAccessCookie(c)
	response.OK(c, gin.H{"message": "Успешный выход"}, nil)
}

// UserMe — текущий пользователь.
// @Summary Текущий пользователь
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Error
// @Router /api/users/me [get]
func (h *REST) UserMe(c *gin.Context) {
	a := actor.Get(c)
	if a == nil || a.ID == 0 {
		response.Unauthorized(c, "Не аутентифицирован")
		return
	}
	u, err := h.svc.UserMe(c.Request.Context(), a.ID)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, u, nil)
}

// UserMePatch — изменить профиль (username, email, img, пароль при указании текущего пароля).
// @Summary Обновить текущего пользователя
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body request.UserMePatchRequest true "Поля профиля"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Router /api/users/me [patch]
func (h *REST) UserMePatch(c *gin.Context) {
	a := actor.Get(c)
	if a == nil || a.ID == 0 {
		response.Unauthorized(c, "Не аутентифицирован")
		return
	}
	var req request.UserMePatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	u, err := h.svc.UserMePatch(c.Request.Context(), a.ID, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, u, nil)
}

// UserAdminPatch — правка пользователя администратором.
// @Summary Обновить пользователя по ID (только админ)
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID пользователя"
// @Param body body request.UserAdminPatchRequest true "Поля (все опционально)"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/users/{id} [patch]
func (h *REST) UserAdminPatch(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req request.UserAdminPatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	u, err := h.svc.UserAdminPatch(c.Request.Context(), caller(c), id, &req)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, u, nil)
}

// UserList — список пользователей (только заведующий/админ).
// @Summary Список пользователей (только заведующий/админ)
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Router /api/users [get]
func (h *REST) UserList(c *gin.Context) {
	users, err := h.svc.UserList(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, users, &response.Meta{Total: len(users)})
}

// UserGet — пользователь по ID.
// @Summary Пользователь по ID (только заведующий/админ)
// @Tags Users
// @Security BearerAuth
// @Param id path int true "ID пользователя"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/users/{id} [get]
func (h *REST) UserGet(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	u, err := h.svc.UserGet(c.Request.Context(), caller(c), id)
	if writeAppError(c, err) {
		return
	}
	response.OK(c, u, nil)
}

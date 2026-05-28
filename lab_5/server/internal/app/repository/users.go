package repository

import (
	"errors"
	"strings"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/auth"
	"invent-web-app/internal/pkg/metrics"
	"invent-web-app/internal/pkg/session"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User registeration
// @Summary Регистрация пользователя
// @Tags Users
// @Accept json
// @Produce json
// @Param user body request.UserRegisterRequest true "Данные регистрации"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/users/register [post]
func (r *Repository) UserRegister(ctx *gin.Context) {
	var req request.UserRegisterRequest

	// Валидация входных данных
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.WithFields(logrus.Fields{
			"http_method": ctx.Request.Method,
			"path":        ctx.Request.URL.Path,
		}).WithError(err).Warn("user_register_validation_failed")
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	// Хэширование пароля
	hashedPW, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	// Создание пользователя в БД
	now := time.Now()
	user := &ds.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPW),
		Role:         req.Role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := r.DB.Create(user).Error; err != nil {
		// Обработка уникальности
		if errors.Is(err, gorm.ErrDuplicatedKey) ||
			(err.Error() != "" && (strings.Contains(err.Error(), "username") || strings.Contains(err.Error(), "email"))) {
			response.Conflict(ctx, "USER_EXISTS", "Пользователь с таким username или email уже существует")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	logrus.WithFields(logrus.Fields{
		"http_method": ctx.Request.Method,
		"path":        ctx.Request.URL.Path,
		"event":       "user_created",
		"user_id":     user.ID,
		"username":    user.Username,
		"email":       user.Email,
		"role":        user.Role,
	}).Info("business_event")

	// Успешный ответ
	response.Created(ctx, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	})
}

// Authentication (login)
// @Summary Аутентификация (JWT + Redis session + cookie)
// @Tags Users
// @Accept json
// @Produce json
// @Param credentials body request.UserAuthRequest true "login (email или username) + password"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 401 {object} response.Error
// @Router /api/users/auth [post]
func (r *Repository) UserAuth(ctx *gin.Context) {
	var req request.UserAuthRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		metrics.IncAuthStatus(400)
		logrus.WithFields(logrus.Fields{
			"http_method": ctx.Request.Method,
			"path":        ctx.Request.URL.Path,
		}).WithError(err).Warn("auth_validation_failed")
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}

	// Find user by email OR username
	var user ds.User
	if err := r.DB.Where("email = ? OR username = ?", req.Login, req.Login).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			metrics.IncAuthStatus(401)
			logrus.WithFields(logrus.Fields{
				"http_method": ctx.Request.Method,
				"path":        ctx.Request.URL.Path,
				"login":       req.Login,
			}).Warn("auth_failed")
			response.Unauthorized(ctx, "Неверный логин или пароль")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	if !user.IsActive {
		metrics.IncAuthStatus(401)
		logrus.WithFields(logrus.Fields{
			"http_method": ctx.Request.Method,
			"path":        ctx.Request.URL.Path,
			"login":       req.Login,
			"user_id":     user.ID,
		}).Warn("auth_failed_user_inactive")
		response.Unauthorized(ctx, "Пользователь деактивирован")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		metrics.IncAuthStatus(401)
		logrus.WithFields(logrus.Fields{
			"http_method": ctx.Request.Method,
			"path":        ctx.Request.URL.Path,
			"login":       req.Login,
			"user_id":     user.ID,
		}).Warn("auth_failed")
		response.Unauthorized(ctx, "Неверный логин или пароль")
		return
	}

	jti := uuid.NewString()
	token, exp, err := auth.SignAccessToken(user.ID, user.Role, jti)
	if err != nil {
		response.InternalError(ctx, err)
		return
	}

	ttl := session.TTL()
	if ttl == 0 {
		ttl = time.Until(exp)
	}
	if err := session.Put(ctx, jti, user.ID, ttl); err != nil {
		response.InternalError(ctx, err)
		return
	}

	actor.SetAccessCookie(ctx, token, exp)
	metrics.IncAuthStatus(200)
	logrus.WithFields(logrus.Fields{
		"http_method": ctx.Request.Method,
		"path":        ctx.Request.URL.Path,
		"user_id":     user.ID,
		"username":    user.Username,
		"email":       user.Email,
		"role":        user.Role,
	}).Info("auth_success")
	response.OK(ctx, gin.H{
		"user_id":    user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"role":       user.Role,
		"expires_at": exp.Format(time.RFC3339),
	}, nil)
}

// Authorization logout (stub)
// @Summary Деавторизация (удаление Redis-сессии + очистка cookie)
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/users/logout [post]
func (r *Repository) UserLogout(ctx *gin.Context) {
	// token from cookie or Authorization
	tokenString := ""
	if authHeader := ctx.GetHeader("Authorization"); strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		tokenString = strings.TrimSpace(authHeader[7:])
	}
	if tokenString == "" {
		if v, err := ctx.Cookie("access_token"); err == nil {
			tokenString = v
		}
	}
	if tokenString != "" {
		if claims, err := auth.ParseAccessToken(tokenString); err == nil && claims != nil && claims.ID != "" {
			_ = session.Delete(ctx, claims.ID)
		}
	}
	actor.ClearAccessCookie(ctx)
	logrus.WithFields(logrus.Fields{
		"http_method": ctx.Request.Method,
		"path":        ctx.Request.URL.Path,
	}).Info("logout")
	response.OK(ctx, gin.H{"message": "Успешный выход"}, nil)
}

// UserMe
// @Summary Текущий пользователь
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Error
// @Router /api/users/me [get]
func (r *Repository) UserMe(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil || a.ID == 0 {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	var user ds.User
	if err := r.DB.Model(&ds.User{}).
		Select("id", "username", "email", "role", "img", "is_active", "created_at", "updated_at").
		Where("id = ?", a.ID).
		First(&user).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}
	r.hydrateImgURLs(ctx.Request.Context(), &user)
	response.OK(ctx, user, nil)
}

// UserList
// @Summary Список пользователей (только заведующий/админ)
// @Tags Users
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Router /api/users [get]
func (r *Repository) UserList(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Недостаточно прав")
		return
	}

	var users []ds.User
	if err := r.DB.Model(&ds.User{}).
		Select("id", "username", "email", "role", "img", "is_active", "created_at", "updated_at").
		Order("id ASC").
		Find(&users).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	r.hydrateImgURLs(ctx.Request.Context(), users)
	response.OK(ctx, users, &response.Meta{Total: len(users)})
}

// UserGet
// @Summary Пользователь по ID (только заведующий/админ)
// @Tags Users
// @Security BearerAuth
// @Param id path int true "ID пользователя"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Router /api/users/{id} [get]
func (r *Repository) UserGet(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Недостаточно прав")
		return
	}

	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var user ds.User
	if err := r.DB.Model(&ds.User{}).
		Select("id", "username", "email", "role", "img", "is_active", "created_at", "updated_at").
		Where("id = ?", id).
		First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Пользователь не найден", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	r.hydrateImgURLs(ctx.Request.Context(), &user)
	response.OK(ctx, user, nil)
}

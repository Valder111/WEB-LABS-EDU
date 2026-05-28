package repository

import (
	"errors"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/singleton"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User registeration
// @Summary Регистрация пользователя
// @Tags Users
// @Accept json
// @Produce json
// @Param user body object true "username, email, password, role"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/users/register [post]
func (r *Repository) UserRegister(ctx *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=100"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Role     string `json:"role" binding:"required,oneof=user laborant admin"`
	}

	// Валидация входных данных
	if err := ctx.ShouldBindJSON(&req); err != nil {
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
	user := &ds.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPW),
		Role:         req.Role,
	}

	if err := r.DB.Create(user).Error; err != nil {
		// Обработка уникальности
		if errors.Is(err, gorm.ErrDuplicatedKey) ||
			(err.Error() != "" && (contains(err.Error(), "username") || contains(err.Error(), "email"))) {
			response.Conflict(ctx, "USER_EXISTS", "Пользователь с таким username или email уже существует")
			return
		}
		response.InternalError(ctx, err)
		return
	}

	// Успешный ответ
	response.Created(ctx, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	})
}

// Authentication (stub)
// @Summary Аутентификация (заглушка)
// @Tags Users
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/users/auth [post]
func (r *Repository) UserAuth(ctx *gin.Context) {
	// Заглушка: возвращаем данные из singleton
	actor := singleton.GetCurrentActor()

	response.OK(ctx, gin.H{
		"user_id":    actor.ID,
		"username":   actor.Username,
		"email":      actor.Email,
		"role":       actor.Role,
		"token":      "fake-jwt-token-for-testing",
		"expires_at": time.Now().Add(24 * time.Hour).Format(time.RFC3339),
	}, nil)
}

// Authorization logout (stub)
// @Summary Деавторизация (заглушка)
// @Tags Users
// @Success 200 {object} response.Response
// @Router /api/users/logout [post]
func (r *Repository) UserLogout(ctx *gin.Context) {
	// в будущем - инвалидация токена, очистка сессии и т.д.
	response.OK(ctx, gin.H{"message": "Успешный выход"}, nil)
}

// ошибки уникальности обрабатываются через эту проверку
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			containsHelper(s, substr))))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

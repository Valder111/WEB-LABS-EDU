package service

import (
	"context"
	"strings"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/auth"
	"invent-web-app/internal/pkg/metrics"
	"invent-web-app/internal/pkg/session"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthSession struct {
	UserID    uint
	Username  string
	Email     string
	Role      string
	Token     string
	JTI       string
	ExpiresAt time.Time
}

func requireAdmin(c *Caller) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	if c.Role != actor.RoleAdmin {
		return apperr.Forbidden("Только администратор")
	}
	return nil
}

func (s *Service) UserCreateByAdmin(ctx context.Context, c *Caller, req *request.UserCreateRequest) (*ds.User, error) {
	if err := requireAdmin(c); err != nil {
		return nil, err
	}
	hashedPW, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user := &ds.User{
		Username:     strings.TrimSpace(req.Username),
		Email:        strings.TrimSpace(strings.ToLower(req.Email)),
		PasswordHash: string(hashedPW),
		Role:         req.Role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.UserCreate(ctx, user); err != nil {
		if s.repo.UserIsDuplicateKey(err) {
			return nil, apperr.Conflict("USER_EXISTS", "Пользователь с таким username или email уже существует")
		}
		return nil, err
	}
	return s.UserMe(ctx, user.ID)
}

func (s *Service) UserAuth(ctx context.Context, req *request.UserAuthRequest) (*AuthSession, error) {
	user, err := s.repo.UserFindByLogin(ctx, req.Login)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			metrics.IncAuthStatus(401)
			return nil, apperr.Unauthorized("Неверный логин или пароль")
		}
		return nil, err
	}
	if !user.IsActive {
		metrics.IncAuthStatus(401)
		return nil, apperr.Unauthorized("Пользователь деактивирован")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		metrics.IncAuthStatus(401)
		return nil, apperr.Unauthorized("Неверный логин или пароль")
	}
	jti := uuid.NewString()
	token, exp, err := auth.SignAccessToken(user.ID, user.Role, jti)
	if err != nil {
		return nil, err
	}
	ttl := session.TTL()
	if ttl == 0 {
		ttl = time.Until(exp)
	}
	if err := session.Put(ctx, jti, user.ID, ttl); err != nil {
		return nil, err
	}
	metrics.IncAuthStatus(200)
	return &AuthSession{
		UserID:    user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		Token:     token,
		JTI:       jti,
		ExpiresAt: exp,
	}, nil
}

func (s *Service) UserLogout(ctx context.Context, tokenString string) {
	if tokenString == "" {
		return
	}
	if claims, err := auth.ParseAccessToken(tokenString); err == nil && claims != nil && claims.ID != "" {
		_ = session.Delete(ctx, claims.ID)
	}
}

func (s *Service) UserMe(ctx context.Context, userID uint) (*ds.User, error) {
	if userID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	user, err := s.repo.UserFindByIDPublic(ctx, userID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, user)
	return user, nil
}

func (s *Service) UserMePatch(ctx context.Context, userID uint, req *request.UserMePatchRequest) (*ds.User, error) {
	if userID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if req == nil {
		return nil, apperr.BadRequest("EMPTY_BODY", "Пустое тело запроса", "")
	}
	if req.NewPassword != nil && (req.CurrentPassword == nil || strings.TrimSpace(*req.CurrentPassword) == "") {
		return nil, apperr.BadRequest("CURRENT_PASSWORD_REQUIRED", "Укажите текущий пароль для смены пароля", "current_password")
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Username != nil {
		updates["username"] = strings.TrimSpace(*req.Username)
	}
	if req.Email != nil {
		updates["email"] = strings.TrimSpace(strings.ToLower(*req.Email))
	}
	if req.Img != nil {
		updates["img"] = strings.TrimSpace(*req.Img)
	}
	if req.NewPassword != nil {
		u, err := s.repo.UserFindByIDWithHash(ctx, userID)
		if err != nil {
			if repository.IsRecordNotFound(err) {
				return nil, apperr.NotFound("NOT_FOUND", "Пользователь не найден", "id")
			}
			return nil, err
		}
		if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(*req.CurrentPassword)); err != nil {
			return nil, apperr.BadRequest("INVALID_PASSWORD", "Неверный текущий пароль", "current_password")
		}
		hashedPW, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updates["password_hash"] = string(hashedPW)
	}

	if len(updates) == 1 {
		return s.UserMe(ctx, userID)
	}

	if _, err := s.repo.UserFindByIDPublic(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.repo.UserUpdateProfile(ctx, userID, updates); err != nil {
		if s.repo.UserIsDuplicateKey(err) {
			return nil, apperr.Conflict("USER_EXISTS", "Пользователь с таким username или email уже существует")
		}
		return nil, err
	}
	return s.UserMe(ctx, userID)
}

func (s *Service) UserAdminPatch(ctx context.Context, c *Caller, id uint, req *request.UserAdminPatchRequest) (*ds.User, error) {
	if err := requireAdmin(c); err != nil {
		return nil, err
	}
	if req == nil {
		return nil, apperr.BadRequest("EMPTY_BODY", "Пустое тело запроса", "")
	}
	if _, err := s.repo.UserFindByIDPublic(ctx, id); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Пользователь не найден", "id")
		}
		return nil, err
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Username != nil {
		updates["username"] = strings.TrimSpace(*req.Username)
	}
	if req.Email != nil {
		updates["email"] = strings.TrimSpace(strings.ToLower(*req.Email))
	}
	if req.Role != nil {
		updates["role"] = strings.TrimSpace(*req.Role)
	}
	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		hashedPW, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updates["password_hash"] = string(hashedPW)
	}
	if req.Img != nil {
		updates["img"] = strings.TrimSpace(*req.Img)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Comment != nil {
		updates["comment"] = *req.Comment
	}

	if len(updates) == 1 {
		return s.UserMe(ctx, id)
	}
	if id == c.ID {
		if req.IsActive != nil && !*req.IsActive {
			return nil, apperr.BadRequest("INVALID_OP", "Нельзя деактивировать свою учётную запись", "is_active")
		}
	}
	if err := s.repo.UserUpdateProfile(ctx, id, updates); err != nil {
		if s.repo.UserIsDuplicateKey(err) {
			return nil, apperr.Conflict("USER_EXISTS", "Пользователь с таким username или email уже существует")
		}
		return nil, err
	}
	return s.UserMe(ctx, id)
}

func (s *Service) UserList(ctx context.Context, c *Caller) ([]ds.User, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleInventoryManager) {
		return nil, apperr.Forbidden("Недостаточно прав")
	}
	users, err := s.repo.UserListPublic(ctx)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, users)
	return users, nil
}

func (s *Service) UserGet(ctx context.Context, c *Caller, id uint) (*ds.User, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleInventoryManager) {
		return nil, apperr.Forbidden("Недостаточно прав")
	}
	user, err := s.repo.UserFindByIDPublic(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Пользователь не найден", "id")
		}
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, user)
	return user, nil
}

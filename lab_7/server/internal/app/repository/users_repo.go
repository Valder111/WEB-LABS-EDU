package repository

import (
	"context"
	"errors"
	"strings"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

func (r *Repository) UserCreate(ctx context.Context, user *ds.User) error {
	return r.DB.WithContext(ctx).Create(user).Error
}

func (r *Repository) UserIsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "username") || strings.Contains(msg, "email")
}

func (r *Repository) UserFindByLogin(ctx context.Context, login string) (*ds.User, error) {
	var user ds.User
	if err := r.DB.WithContext(ctx).Where("email = ? OR username = ?", login, login).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) UserFindByIDPublic(ctx context.Context, id uint) (*ds.User, error) {
	var user ds.User
	if err := r.DB.WithContext(ctx).Model(&ds.User{}).
		Select("id", "username", "email", "role", "img", "is_active", "comment", "created_at", "updated_at").
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) UserFindByIDWithHash(ctx context.Context, id uint) (*ds.User, error) {
	var user ds.User
	if err := r.DB.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) UserUpdateProfile(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.User{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) UserListPublic(ctx context.Context) ([]ds.User, error) {
	var users []ds.User
	if err := r.DB.WithContext(ctx).Model(&ds.User{}).
		Select("id", "username", "email", "role", "img", "is_active", "comment", "created_at", "updated_at").
		Order("created_at DESC").
		Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

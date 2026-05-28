package repository

import (
	"fmt"
	"invent-web-app/internal/pkg/storage"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository struct {
	DB      *gorm.DB
	Storage storage.Storage
}

// new - подключение к БД
func New(dsn string, st storage.Storage) (*Repository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &Repository{DB: db, Storage: st}, nil
}

// Для тестов
func NewTest(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

// Закрытие соединения (пока не используется)
func NewRepository() (*Repository, error) {
	return &Repository{}, nil
}

// ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ

// parseID — парсинг числового ID из строки
func parseID(s string) (int, error) {
	var id int
	_, err := fmt.Sscanf(s, "%d", &id)
	return id, err
}

func parseUintID(s string) (uint, error) {
	id, err := parseID(s)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid id")
	}
	return uint(id), nil
}

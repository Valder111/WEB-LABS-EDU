package repository

import (
	"invent-web-app/internal/pkg/storage"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository struct {
	DB      *gorm.DB
	Storage storage.Storage
}

func New(dsn string, st storage.Storage) (*Repository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &Repository{DB: db, Storage: st}, nil
}

func NewTest(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

func NewRepository() (*Repository, error) {
	return &Repository{}, nil
}

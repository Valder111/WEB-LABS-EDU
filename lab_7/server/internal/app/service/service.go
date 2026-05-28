package service

import (
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/storage"
)

type Service struct {
	repo              *repository.Repository
	frontendPublicURL string
	uploadLimits      storage.UploadLimits
}

func New(r *repository.Repository, frontendPublicURL string, uploadLimits storage.UploadLimits) *Service {
	return &Service{repo: r, frontendPublicURL: frontendPublicURL, uploadLimits: uploadLimits}
}

// Caller — текущий пользователь из middleware (без gin.Context).
type Caller struct {
	ID       uint
	Username string
	Role     string
}

package service

import (
	"context"
	"time"
)

func (s *Service) HealthData(ctx context.Context) (map[string]any, error) {
	if err := s.repo.HealthPing(ctx); err != nil {
		return nil, err
	}
	return map[string]any{
		"status":    "ok",
		"service":   "invent-web-app",
		"version":   "1.0.0",
		"timestamp": time.Now().Format(time.RFC3339),
		"database":  "connected",
	}, nil
}

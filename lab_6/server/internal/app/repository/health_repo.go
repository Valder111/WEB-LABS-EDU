package repository

import (
	"context"
)

func (r *Repository) HealthPing(ctx context.Context) error {
	db, err := r.DB.DB()
	if err != nil {
		return err
	}
	return db.PingContext(ctx)
}

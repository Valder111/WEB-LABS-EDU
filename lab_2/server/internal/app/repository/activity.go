package repository

import (
	"fmt"
	"invent-web-app/internal/app/ds"
)

func (r *Repository) GetLastActivities() ([]ds.Activity, error) {
	var lastActivities []ds.Activity
	err := r.db.Find(&lastActivities).Error
	if err != nil {
		return nil, err
	}
	if len(lastActivities) == 0 {
		return nil, fmt.Errorf("Массив пустой")
	}
	return lastActivities, nil
}

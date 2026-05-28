package repository

import (
	"fmt"
	"invent-web-app/internal/app/ds"
	"time"
)

func (r *Repository) GetAbleLaborants() ([]string, error) {
	var laborants []string

	err := r.db.Model(&ds.User{}).
		Where("role = ?", "laborant").
		Pluck("username", &laborants).Error

	return laborants, err
}

func (r *Repository) CreateTicket(ticket *ds.Ticket) error {
	tx := r.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	ticket.CreatedAt = time.Now()
	ticket.UpdatedAt = time.Now()
	if ticket.Status == "" {
		ticket.Status = "Черновик"
	}

	if err := tx.Create(ticket).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("ошибка создания заявки: %w", err)
	}

	activity := ds.Activity{
		TicketID:    &ticket.ID,
		Action:      "Создание тикета",
		Object:      ticket.Title,
		Author:      ticket.Author,
		Description: "Заявка создана пользователем.",
		CreatedAt:   time.Now(),
	}

	if err := tx.Create(&activity).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("ошибка логирования: %w", err)
	}

	return tx.Commit().Error
}

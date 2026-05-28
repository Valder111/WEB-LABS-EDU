package service

import (
	"errors"
	"invent-web-app/internal/app/repository"
)

var (
	ErrNotCreator    = errors.New("только создатель может выполнить это действие")
	ErrNotModerator  = errors.New("это действие может выполнить только администратор")
	ErrInvalidStatus = errors.New("недопустимый переход статуса")
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// Заявки
/*
func (s *Service) TicketForm(userID, ticketID int) error {
	// 1. Получаем заявку с элементами
	ticket, err := s.repo.Tickets.GetWithItems(ticketID)
	if err != nil {
		return err
	}

	// 2. Проверка: только создатель
	if ticket.AuthorID != userID {
		return ErrNotCreator
	}

	// 3. Проверка: статус должен быть "draft"
	if ticket.Status.Code != "draft" {
		return ErrInvalidStatus
	}

	// 4. Проверка: обязательные поля
	if ticket.Title == "" || len(ticket.Items) == 0 {
		return ErrRequiredFields
	}

	// 5. Расчёт: формула из лаб-2
	total := s.calculateTotal(ticket.Items)

	// 6. Обновляем через repository (транзакция внутри)
	return s.repo.Tickets.Form(ticketID, total)
}
*/

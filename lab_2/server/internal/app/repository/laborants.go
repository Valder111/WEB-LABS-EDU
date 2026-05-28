package repository

import (
	"fmt"
	"invent-web-app/internal/app/ds"
)

func (r *Repository) GetTickets() ([]ds.Ticket, error) {
	var tickets []ds.Ticket
	err := r.db.Find(&tickets).Error
	if err != nil {
		return nil, err
	}
	if len(tickets) == 0 {
		return nil, fmt.Errorf("Массив пустой")
	}
	return tickets, err
}

// Временное решение для POST-удаления:
func (r *Repository) ExecSQL(query string, args ...interface{}) (int64, error) {
	result := r.db.Exec(query, args...)
	return result.RowsAffected, result.Error
}

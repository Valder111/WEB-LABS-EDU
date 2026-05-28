package ds

import (
	"time"
)

type Ticket struct {
	ID          int       `gorm:"primaryKey"`
	Title       string    `gorm:"type:varchar(100)"`
	Laborant    string    `gorm:"type:varchar(100)"`
	Author      string    `gorm:"type:varchar(100)"`
	Status      string    `gorm:"type:varchar(50);default:'Черновик'"` // Черновик, Новая, В процессе, Завершена
	Description string    `gorm:"type:varchar(200)"`
	CreatedAt   time.Time `gorm:"type:timestamptz;column:created_at"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;column:updated_at"`

	Items      []Ticket_Object `gorm:"foreignKey:TicketID"`
	Activities []Activity      `gorm:"foreignKey:TicketID"`
}

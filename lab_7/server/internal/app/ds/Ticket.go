package ds

import (
	"time"
)

type Ticket struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	AuthorID    uint      `gorm:"not null;index" json:"author_id"` // FK → Users (автор)
	LaborantID  *uint     `gorm:"index" json:"laborant_id"`        // FK → Users (исполнитель, nullable)
	Type        string    `gorm:"not null;size:50;check:type IN ('repair', 'network', 'hardware', 'software')" json:"type"`
	Status      string    `gorm:"not null;size:50;check:status IN ('draft', 'in_progress', 'done', 'cancelled')" json:"status"`
	Name        string    `gorm:"not null;size:200" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Comment     string    `gorm:"type:text" json:"comment"`
	IsActive    bool      `gorm:"default:true" json:"is_active"` // для логического удаления тикетов
	CreatedAt   time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Author   User         `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Laborant *User        `gorm:"foreignKey:LaborantID" json:"laborant,omitempty"`
	Items    []TicketItem `gorm:"foreignKey:TicketID" json:"items,omitempty"`
}

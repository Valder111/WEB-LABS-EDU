package ds

import (
	"time"
)

type Ticket struct {
	ID           int          `gorm:"primaryKey" json:"id"`
	TicketNumber string       `gorm:"column:ticket_number;type:varchar(20);uniqueIndex;not null" json:"ticket_number"`
	Title        string       `gorm:"type:varchar(200);not null" json:"title"`
	Description  string       `gorm:"type:text" json:"description"`
	StatusID     int          `gorm:"column:status_id;not null;index" json:"status_id"`
	Status       TicketStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`
	Priority     string       `gorm:"type:varchar(20);not null;default:'medium';check:priority IN ('low', 'medium', 'high', 'critical')" json:"priority"`
	AuthorID     int          `gorm:"column:author_id;not null;index" json:"author_id"`
	Author       User         `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	LaborantID   *int         `gorm:"column:laborant_id;index" json:"laborant_id"`
	Laborant     *User        `gorm:"foreignKey:LaborantID" json:"laborant,omitempty"`
	ApprovedBy   *int         `gorm:"column:approved_by;index" json:"approved_by"`
	DueDate      *time.Time   `gorm:"column:due_date;type:timestamptz" json:"due_date"`
	CompletedAt  *time.Time   `gorm:"column:completed_at;type:timestamptz" json:"completed_at"`
	CreatedAt    time.Time    `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt    time.Time    `gorm:"type:timestamptz;not null" json:"updated_at"`

	Items      []TicketItem  `gorm:"foreignKey:TicketID" json:"items,omitempty"`
	Activities []ActivityLog `gorm:"foreignKey:EntityID;foreignKeys:EntityType" json:"-"`
}

package ds

import (
	"time"
)

type TicketItem struct {
	ID              int               `gorm:"primaryKey" json:"id"`
	TicketID        int               `gorm:"column:ticket_id;not null;index;uniqueIndex:idx_ticket_instance_action" json:"ticket_id"`
	Ticket          Ticket            `gorm:"foreignKey:TicketID" json:"-"`
	InstanceID      int               `gorm:"column:instance_id;not null;index;uniqueIndex:idx_ticket_instance_action" json:"instance_id"`
	Instance        EquipmentInstance `gorm:"foreignKey:InstanceID" json:"instance,omitempty"`
	Quantity        int               `gorm:"not null;default:1" json:"quantity"`
	Comment         string            `gorm:"type:text" json:"comment"`
	ActionType      string            `gorm:"column:action_type;type:varchar(50);not null;default:'request';check:action_type IN ('request', 'repair', 'move', 'write_off', 'return')" json:"action_type"`
	Status          string            `gorm:"type:varchar(50);not null;default:'pending';check:status IN ('pending', 'approved', 'rejected', 'completed', 'cancelled')" json:"status"`
	ProcessedBy     *int              `gorm:"column:processed_by;index" json:"processed_by"`
	ProcessedAt     *time.Time        `gorm:"column:processed_at;type:timestamptz" json:"processed_at"`
	RejectionReason string            `gorm:"column:rejection_reason;type:text" json:"rejection_reason"`
	CreatedAt       time.Time         `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt       time.Time         `gorm:"type:timestamptz;not null" json:"updated_at"`
}

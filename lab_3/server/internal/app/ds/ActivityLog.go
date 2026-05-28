package ds

import (
	"time"
)

type ActivityLog struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	UserID      *int      `gorm:"column:user_id;index" json:"user_id"`
	User        *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	EntityType  string    `gorm:"column:entity_type;type:varchar(50);not null;check:entity_type IN ('user', 'ticket', 'equipment_instance', 'equipment_model', 'location')" json:"entity_type"`
	EntityID    int       `gorm:"column:entity_id;not null;index" json:"entity_id"`
	Action      string    `gorm:"type:varchar(50);not null;check:action IN ('create', 'update', 'delete', 'status_change', 'assign', 'comment')" json:"action"`
	OldValues   string    `gorm:"type:jsonb" json:"old_values"`
	NewValues   string    `gorm:"type:jsonb" json:"new_values"`
	Description string    `gorm:"type:text" json:"description"`
	IPAddress   string    `gorm:"column:ip_address;type:inet" json:"ip_address"`
	UserAgent   string    `gorm:"type:text" json:"user_agent"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null" json:"created_at"`
}

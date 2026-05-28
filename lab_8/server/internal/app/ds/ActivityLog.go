package ds

import (
	"time"
)

type ActivityLog struct {
	// Кто совершил действие (если известно)
	ID     uint  `gorm:"primaryKey" json:"id"`
	UserID *uint `gorm:"index" json:"user_id"`

	// Универсальная ссылка на сущность, которую затронули
	// Например: entity_type="ticket", entity_id=<id>
	EntityType string `gorm:"size:64;index:idx_activity_entity,priority:1" json:"entity_type"`
	EntityID   *uint  `gorm:"index:idx_activity_entity,priority:2" json:"entity_id"`

	// Доп. ссылки на "участников" события (для богатого аудита)
	// (nullable; заполняются только где это уместно)
	TicketID   *uint `gorm:"index" json:"ticket_id,omitempty"`
	ModelID    *uint `gorm:"index" json:"model_id,omitempty"`
	InstanceID *uint `gorm:"index" json:"instance_id,omitempty"`

	FromLocationID *uint `gorm:"index" json:"from_location_id,omitempty"`
	ToLocationID   *uint `gorm:"index" json:"to_location_id,omitempty"`

	FromStatus *string `gorm:"size:50" json:"from_status,omitempty"`
	ToStatus   *string `gorm:"size:50" json:"to_status,omitempty"`

	Activity string `gorm:"not null;size:100" json:"activity"`
	Type     string `gorm:"not null;size:50" json:"type"`
	Comment  string `gorm:"type:text" json:"comment"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	// NO UpdatedAt! Логи не изменяются

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

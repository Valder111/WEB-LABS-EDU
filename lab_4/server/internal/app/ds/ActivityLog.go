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

	Activity string `gorm:"not null;size:100" json:"activity"`
	Type     string `gorm:"not null;size:50" json:"type"`
	Comment  string `gorm:"type:text" json:"comment"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	// NO UpdatedAt! Логи не изменяются

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

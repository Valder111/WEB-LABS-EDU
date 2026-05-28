package ds

import (
	"time"
)

type Notification struct {
	ID          int        `gorm:"primaryKey" json:"id"`
	UserID      int        `gorm:"column:user_id;not null;index" json:"user_id"`
	User        User       `gorm:"foreignKey:UserID" json:"-"`
	Title       string     `gorm:"type:varchar(200);not null" json:"title"`
	Message     string     `gorm:"type:text;not null" json:"message"`
	Type        string     `gorm:"type:varchar(50);not null;default:'info';check:type IN ('info', 'warning', 'error', 'success')" json:"type"`
	IsRead      bool       `gorm:"column:is_read;not null;default:false;index" json:"is_read"`
	RelatedType string     `gorm:"column:related_type;type:varchar(50)" json:"related_type"`
	RelatedID   *int       `gorm:"column:related_id" json:"related_id"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;not null" json:"created_at"`
	ReadAt      *time.Time `gorm:"column:read_at;type:timestamptz" json:"read_at"`
}

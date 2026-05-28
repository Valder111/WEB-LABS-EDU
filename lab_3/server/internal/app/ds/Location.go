package ds

import (
	"time"
)

type Location struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"name"`
	Building    string    `gorm:"type:varchar(50)" json:"building"`
	Room        string    `gorm:"type:varchar(20)" json:"room"`
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"column:is_active;not null;default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null" json:"created_at"`

	Equipment []EquipmentInstance `gorm:"foreignKey:LocationID" json:"-"`
}

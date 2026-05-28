package ds

import (
	"time"
)

type EquipmentCategory struct {
	ID          int                `gorm:"primaryKey" json:"id"`
	Name        string             `gorm:"type:varchar(100);uniqueIndex;not null" json:"name"`
	ParentID    *int               `gorm:"column:parent_id" json:"parent_id"`
	Parent      *EquipmentCategory `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Description string             `gorm:"type:text" json:"description"`
	CreatedAt   time.Time          `gorm:"type:timestamptz;not null" json:"created_at"`

	Models []EquipmentModel `gorm:"foreignKey:CategoryID" json:"-"`
}

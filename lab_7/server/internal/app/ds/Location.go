package ds

import (
	"time"
)

type Location struct {
	ID uint `gorm:"primaryKey" json:"id"`

	Name        string `gorm:"not null;size:200" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Comment     string `gorm:"type:text" json:"comment"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Instances []EquipmentInstance `gorm:"foreignKey:LocationID" json:"-"`
}

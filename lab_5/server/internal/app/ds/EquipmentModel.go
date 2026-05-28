package ds

import (
	"time"
)

type EquipmentModel struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TypeID        uint      `gorm:"not null;index" json:"type_id"` // FK → EquipmentCategories
	Name          string    `gorm:"not null;size:200" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	Is_Consumable bool      `gorm:"not null;" json:"is_consumable"`
	Count         int       `gorm:"default:0" json:"count"`
	Img           string    `gorm:"size:255" json:"img"`
	ImgURL        string    `gorm:"-" json:"img_url,omitempty"`
	Comment       string    `gorm:"type:text" json:"comment"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Type      EquipmentCategory   `gorm:"foreignKey:TypeID" json:"type,omitempty"`
	Instances []EquipmentInstance `gorm:"foreignKey:ModelID" json:"-"`
}

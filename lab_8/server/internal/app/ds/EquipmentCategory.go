package ds

import (
	"time"
)

type EquipmentCategory struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"uniqueIndex;not null;size:100" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Img         string `gorm:"size:255" json:"img"`
	ImgURL      string `gorm:"-" json:"img_url,omitempty"`
	Comment     string `gorm:"type:text" json:"comment"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Models []EquipmentModel `gorm:"foreignKey:TypeID" json:"-"`
}

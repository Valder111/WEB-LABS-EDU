package ds

import (
	"time"
)

type EquipmentModel struct {
	ID                    int               `gorm:"primaryKey" json:"id"`
	CategoryID            int               `gorm:"column:category_id;not null;index" json:"category_id"`
	Category              EquipmentCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Manufacturer          string            `gorm:"type:varchar(100)" json:"manufacturer"`
	ModelName             string            `gorm:"column:model_name;type:varchar(200);not null" json:"model_name"`
	ModelNumber           string            `gorm:"column:model_number;type:varchar(100)" json:"model_number"`
	Specifications        string            `gorm:"type:jsonb" json:"specifications"`
	DefaultWarrantyMonths int               `gorm:"column:default_warranty_months;default:12" json:"default_warranty_months"`
	ImageURL              string            `gorm:"column:image_url;type:varchar(255)" json:"image_url"`
	Description           string            `gorm:"type:text" json:"description"`
	IsActive              bool              `gorm:"column:is_active;not null;default:true;index" json:"is_active"`
	CreatedAt             time.Time         `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt             time.Time         `gorm:"type:timestamptz;not null" json:"updated_at"`

	Instances []EquipmentInstance `gorm:"foreignKey:ModelID" json:"-"`
}

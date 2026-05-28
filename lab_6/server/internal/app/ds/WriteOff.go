package ds

import (
	"time"
)

type WriteOff struct {
	ID uint `gorm:"primaryKey" json:"id"`

	ItemID         *uint `gorm:"index" json:"item_id"`                   // FK → EquipmentInstances (nullable)
	ModelID        uint  `gorm:"not null;index" json:"model_id"`         // FK → EquipmentModels
	AuthorizedByID uint  `gorm:"not null;index" json:"authorized_by_id"` // FK → Users

	// Метаданные акта списания
	Name      string `gorm:"not null;size:200" json:"name"`
	Reason    string `gorm:"type:text" json:"reason"`
	ActNumber string `gorm:"not null;size:128;uniqueIndex" json:"act_number"`

	// Параметры списания
	Quantity int `gorm:"not null;default:1;check:quantity > 0" json:"quantity"`

	Comment   string    `gorm:"type:text" json:"comment"`
	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`

	Item         *EquipmentInstance `gorm:"foreignKey:ItemID" json:"item,omitempty"`
	Model        EquipmentModel     `gorm:"foreignKey:ModelID" json:"model,omitempty"`
	AuthorizedBy User               `gorm:"foreignKey:AuthorizedByID" json:"authorized_by,omitempty"`
}

package ds

import (
	"time"

	"github.com/google/uuid"
)

type EquipmentInstance struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	ModelID    uint  `gorm:"not null;index" json:"model_id"` // FK → EquipmentModels
	LocationID *uint `gorm:"index" json:"location_id"`       // FK → Locations (nullable)

	Name          string    `gorm:"size:200" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	InventNumber  int       `gorm:"uniqueIndex" json:"invent_number"`
	FactoryNumber string    `gorm:"size:255" json:"factory_number"` // заводской номер
	Status        string    `gorm:"not null;size:50;check:status IN ('available', 'in_use', 'maintenance', 'written_off')" json:"status"`
	QRToken       uuid.UUID `gorm:"column:qr_token;type:uuid;not null;default:uuid_generate_v4()" json:"qr_token"`
	QrImg         string    `gorm:"column:qr_img;size:255" json:"qr_img"`
	Img           string    `gorm:"size:255" json:"img"`
	ImgURL        string    `gorm:"-" json:"img_url,omitempty"`
	QrImgURL      string    `gorm:"-" json:"qr_img_url,omitempty"`
	Comment       string    `gorm:"type:text" json:"comment"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Model EquipmentModel `gorm:"foreignKey:ModelID" json:"model,omitempty"`
	// Location — текущее местоположение экземпляра оборудования (если задано)
	Location *Location    `gorm:"foreignKey:LocationID" json:"location,omitempty"`
	Items    []TicketItem `gorm:"foreignKey:InstanceID" json:"-"`
}

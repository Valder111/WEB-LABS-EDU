package ds

import (
	"time"

	"github.com/google/uuid"
)

type EquipmentInstance struct {
	ID              int             `gorm:"primaryKey" json:"id"`
	ModelID         int             `gorm:"column:model_id;not null;index" json:"model_id"`
	Model           EquipmentModel  `gorm:"foreignKey:ModelID" json:"model,omitempty"`
	LocationID      *int            `gorm:"column:location_id;index" json:"location_id"`
	Location        *Location       `gorm:"foreignKey:LocationID" json:"location,omitempty"`
	StatusID        int             `gorm:"column:status_id;not null;index" json:"status_id"`
	Status          EquipmentStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`
	SerialNumber    string          `gorm:"column:serial_number;type:varchar(100)" json:"serial_number"`
	InventoryNumber string          `gorm:"column:inventory_number;type:varchar(50);uniqueIndex" json:"inventory_number"`
	QRToken         uuid.UUID       `gorm:"column:qr_token;type:uuid;not null;default:uuid_generate_v4()" json:"qr_token"`
	PurchaseDate    *time.Time      `gorm:"column:purchase_date;type:date" json:"purchase_date"`
	WarrantyEndDate *time.Time      `gorm:"column:warranty_end_date;type:date" json:"warranty_end_date"`
	PurchasePrice   *float64        `gorm:"column:purchase_price;type:decimal(12,2)" json:"purchase_price"`
	Supplier        string          `gorm:"type:varchar(200)" json:"supplier"`
	Notes           string          `gorm:"type:text" json:"notes"`
	IsActive        bool            `gorm:"column:is_active;not null;default:true;index" json:"is_active"`
	CreatedAt       time.Time       `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"type:timestamptz;not null" json:"updated_at"`
	CreatedBy       *int            `gorm:"column:created_by;index" json:"created_by"`
	UpdatedBy       *int            `gorm:"column:updated_by;index" json:"updated_by"`

	StatusHistory []EquipmentStatusHistory `gorm:"foreignKey:InstanceID" json:"-"`
	TicketItems   []TicketItem             `gorm:"foreignKey:InstanceID" json:"-"`
}

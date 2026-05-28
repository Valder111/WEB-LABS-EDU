package ds

import (
	"time"
)

type TicketItem struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	TicketID   uint  `gorm:"not null;index" json:"ticket_id"`                                                                        // FK → Tickets
	ModelID    uint  `gorm:"not null;index" json:"model_id"`                                                                         // FK → EquipmentModels (что выдали)
	InstanceID *uint `gorm:"index;check:instance_or_model,((instance_id IS NOT NULL) OR (model_id IS NOT NULL))" json:"instance_id"` // FK → EquipmentInstances (конкретный экземпляр; NULL для расходников)

	Quantity int    `gorm:"not null;default:1;check:qty_positive,(quantity > 0);check:qty_for_instance,((instance_id IS NULL) OR (quantity = 1))" json:"quantity"`
	Comment  string `gorm:"type:text" json:"comment"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Ticket   Ticket             `gorm:"foreignKey:TicketID" json:"-"`
	Model    EquipmentModel     `gorm:"foreignKey:ModelID" json:"model,omitempty"`
	Instance *EquipmentInstance `gorm:"foreignKey:InstanceID" json:"instance,omitempty"`
}

/*
ticket_items
------------
id (PK)
ticket_id (FK)
model_id (FK)        ← всегда заполнен (ЧТО выдали)
instance_id (FK)     ← NULL для расходников (КОНКРЕТНЫЙ экземпляр)
quantity
*/

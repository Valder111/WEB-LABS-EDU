package ds

import (
	"time"
)

type Ticket_Object struct {
	TicketID uint `gorm:"primaryKey;column:ticket_id"`
	ObjectID uint `gorm:"primaryKey;column:object_id"`

	Comment string `gorm:"type:text"`

	CreatedAt time.Time `gorm:"type:timestamptz"`

	//GORN JOINS:
	Ticket Ticket       `gorm:"foreignKey:TicketID"`
	Object InventObject `gorm:"foreignKey:ObjectID"`
}

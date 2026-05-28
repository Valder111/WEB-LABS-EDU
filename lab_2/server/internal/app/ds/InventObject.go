package ds

import (
	"time"
)

type InventObject struct {
	ID          int       `gorm:"primaryKey"`
	Title       string    `gorm:"type:varchar(100);not null"`
	Type        string    `gorm:"type:varchar(100)"`
	Place       string    `gorm:"type:varchar(100)"`
	Count       int       `gorm:"type:int"` //TMP!!!
	Img         string    `gorm:"type:varchar(255)"`
	QRToken     string    `gorm:"type:uuid"`
	Description string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"type:timestamptz"`
	UpdatedAt   time.Time `gorm:"type:timestamptz"`

	TicketObjects []Ticket_Object `gorm:"foreignKey:ObjectID"`
}

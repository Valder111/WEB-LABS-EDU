package ds

import (
	"time"
)

type Activity struct {
	ID int `gorm:"primaryKey"`

	TicketID *int `gorm:"column:ticket_id;index"`
	//Ticket   *Ticket `gorm:"foreignKey:TicketID"` //GORM JOINS

	Action      string    `gorm:"type:varchar(100)"`
	Object      string    `gorm:"type:varchar(100)"`
	Author      string    `gorm:"type:varchar(100)"`
	Description string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"type:timestamptz"`
}

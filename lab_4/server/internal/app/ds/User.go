package ds

import (
	"time"
)

type User struct {
	ID uint `gorm:"primaryKey" json:"id"`

	Username     string `gorm:"uniqueIndex;not null;size:100" json:"username"`
	Email        string `gorm:"uniqueIndex;not null;size:100" json:"email"`
	PasswordHash string `gorm:"not null;size:255" json:"-"`
	Role         string `gorm:"not null;size:32" json:"role"`
	Img          string `gorm:"size:255" json:"img"`
	IsActive     bool   `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`

	// Связи
	AuthoredTickets []Ticket `gorm:"foreignKey:AuthorID" json:"-"`
	AssignedTickets []Ticket `gorm:"foreignKey:LaborantID" json:"-"`
}

package ds

import (
	"time"
)

type User struct {
	ID           int        `gorm:"primaryKey" json:"id"`
	Username     string     `gorm:"type:varchar(100);uniqueIndex;not null" json:"username"`
	Email        string     `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	PasswordHash string     `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Role         string     `gorm:"type:varchar(20);not null;check:role IN ('user', 'laborant', 'admin')" json:"role"`
	FullName     string     `gorm:"column:full_name;type:varchar(200)" json:"full_name"`
	Phone        string     `gorm:"type:varchar(20)" json:"phone"`
	Department   string     `gorm:"type:varchar(100);default:'ИСиТ'" json:"department"`
	IsActive     bool       `gorm:"column:is_active;not null;default:true" json:"is_active"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at" json:"last_login_at"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;not null" json:"updated_at"`

	// Relations
	AuthoredTickets  []Ticket            `gorm:"foreignKey:AuthorID" json:"-"`
	LaborantTickets  []Ticket            `gorm:"foreignKey:LaborantID" json:"-"`
	CreatedEquipment []EquipmentInstance `gorm:"foreignKey:CreatedBy" json:"-"`
	Notifications    []Notification      `gorm:"foreignKey:UserID" json:"-"`
}

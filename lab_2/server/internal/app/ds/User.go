package ds

import (
	"time"
)

type User struct {
	ID        int       `gorm:"primaryKey"`
	Username  string    `gorm:"type:varchar(100);unique"`
	Role      string    `gorm:"type:varchar(20);default:'user'"` // user, laborant, admin
	Email     string    `gorm:"type:varchar(100);unique"`
	Password  string    `gorm:"type:varchar(60)"` // bcrypt hash length
	CreatedAt time.Time `gorm:"type:timestamptz"`
	UpdatedAt time.Time `gorm:"type:timestamptz"`
}

/*
// HashPassword hashes the password before storing
func (u *User) HashPassword(plainPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// VerifyPassword checks if the provided password matches the hash
func (u *User) VerifyPassword(plainPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(plainPassword))
}
*/

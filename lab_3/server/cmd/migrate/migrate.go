package main

import (
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/dsn"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()
	db, err := gorm.Open(postgres.Open(dsn.FromEnv()), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	// Migrate the schema
	err = db.AutoMigrate(
		&ds.User{},
		&ds.ActivityLog{},
		&ds.EquipmentCategory{},
		&ds.EquipmentModel{},
		&ds.EquipmentInstance{},
		&ds.EquipmentStatus{},
		&ds.EquipmentStatusHistory{},
		&ds.Location{},
		&ds.Ticket{},
		&ds.TicketItem{},
		&ds.TicketStatus{},
		&ds.Notification{},
	)
	if err != nil {
		panic("cant migrate db: " + err.Error())
	}
}

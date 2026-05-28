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
		&ds.InventObject{},
		&ds.Ticket{},
		&ds.Ticket_Object{},
		&ds.Activity{},
	)
	if err != nil {
		panic("cant migrate db: " + err.Error())
	}
}

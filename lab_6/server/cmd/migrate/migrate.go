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

	// Должно сущшествовать до миграции, иначе не будет работать генерация UUID для QRToken
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		panic(`cant create extension "uuid-ossp": ` + err.Error())
	}
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "pgcrypto";`).Error; err != nil {
		panic(`cant create extension "pgcrypto": ` + err.Error())
	}

	// Migrate the schema
	err = db.AutoMigrate(
		&ds.User{},
		&ds.ActivityLog{},
		&ds.Document{},
		&ds.Location{},
		&ds.EquipmentCategory{},
		&ds.EquipmentModel{},
		&ds.EquipmentInstance{},
		&ds.Ticket{},
		&ds.TicketItem{},
		&ds.WriteOff{},
	)
	if err != nil {
		panic("cant migrate db: " + err.Error())
	}

	// Нормализация схемы для nullable FK полей.
	// AutoMigrate может не убирать DEFAULT/NOT NULL с уже созданных колонок.
	if err := db.Exec(`ALTER TABLE IF EXISTS tickets ALTER COLUMN laborant_id DROP DEFAULT;`).Error; err != nil {
		panic("cant alter tickets.laborant_id drop default: " + err.Error())
	}
	if err := db.Exec(`ALTER TABLE IF EXISTS tickets ALTER COLUMN laborant_id DROP NOT NULL;`).Error; err != nil {
		panic("cant alter tickets.laborant_id drop not null: " + err.Error())
	}
	if err := db.Exec(`UPDATE tickets SET laborant_id = NULL WHERE laborant_id = 0;`).Error; err != nil {
		panic("cant normalize tickets.laborant_id: " + err.Error())
	}
}

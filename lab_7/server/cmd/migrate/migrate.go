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

	// NEED TO BE DELETED!:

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

	// Статусы экземпляров: active | broken | written_off (GORM: chk_equipment_instances_status).
	_ = db.Exec(`ALTER TABLE equipment_instances DROP CONSTRAINT IF EXISTS chk_equipment_instances_status;`).Error
	_ = db.Exec(`ALTER TABLE equipment_instances DROP CONSTRAINT IF EXISTS equipment_instances_status_check;`).Error
	if err := db.Exec(`UPDATE equipment_instances SET status = 'active' WHERE status IN ('available', 'in_use');`).Error; err != nil {
		panic("cant migrate equipment_instances status to active: " + err.Error())
	}
	if err := db.Exec(`UPDATE equipment_instances SET status = 'broken' WHERE status = 'maintenance';`).Error; err != nil {
		panic("cant migrate equipment_instances status to broken: " + err.Error())
	}
	if err := db.Exec(`
		ALTER TABLE equipment_instances
		ADD CONSTRAINT chk_equipment_instances_status
		CHECK (status IN ('active', 'broken', 'written_off'));
	`).Error; err != nil {
		panic("cant add chk_equipment_instances_status: " + err.Error())
	}

	_ = db.Exec(`ALTER TABLE documents DROP CONSTRAINT IF EXISTS doc_owner_one_or_none;`).Error
	if err := db.Exec(`ALTER TABLE documents ADD COLUMN IF NOT EXISTS instance_id bigint;`).Error; err != nil {
		panic("cant add documents.instance_id: " + err.Error())
	}
	if err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_documents_instance_id ON documents(instance_id);`).Error; err != nil {
		panic("cant index documents.instance_id: " + err.Error())
	}
	if err := db.Exec(`
		ALTER TABLE documents
		ADD CONSTRAINT doc_owner_one_or_none CHECK (
			(ticket_id IS NULL AND model_id IS NULL AND instance_id IS NULL)
			OR (ticket_id IS NOT NULL AND model_id IS NULL AND instance_id IS NULL)
			OR (ticket_id IS NULL AND model_id IS NOT NULL AND instance_id IS NULL)
			OR (ticket_id IS NULL AND model_id IS NULL AND instance_id IS NOT NULL)
		);
	`).Error; err != nil {
		panic("cant add documents doc_owner_one_or_none: " + err.Error())
	}
}

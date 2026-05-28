package ds

import "time"

// Document — прикреплённый файл (документ) к модели/заявке или к платформе.
// Документ может принадлежать:
// - тикету (ticket_id != NULL, model_id == NULL)
// - модели (ticket_id == NULL, model_id != NULL)
// - платформе (ticket_id == NULL, model_id == NULL)
type Document struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// Владелец документа:
	// - либо ровно один FK (ticket_id XOR model_id)
	// - либо нет владельца (глобальный документ платформы)
	TicketID *uint `gorm:"index;check:doc_owner_one_or_none,((ticket_id IS NULL AND model_id IS NULL) OR (ticket_id IS NOT NULL AND model_id IS NULL) OR (ticket_id IS NULL AND model_id IS NOT NULL))" json:"ticket_id,omitempty"`
	ModelID  *uint `gorm:"index" json:"model_id,omitempty"`

	// Метаданные файла (в MinIO хранится по object key)
	ObjectKey   string `gorm:"not null;size:512;index" json:"object_key"`
	Filename    string `gorm:"not null;size:255" json:"filename"`
	ContentType string `gorm:"not null;size:128" json:"content_type"`
	Size        int64  `gorm:"not null;check:doc_size_positive,(size >= 0)" json:"size"`
	IsPublic    bool   `gorm:"not null;default:false;index" json:"is_public"`

	UploadedByID *uint  `gorm:"index" json:"uploaded_by_id,omitempty"`
	Comment      string `gorm:"type:text" json:"comment"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`

	URL string `gorm:"-" json:"url,omitempty"`

	// Связи
	Ticket     *Ticket         `gorm:"foreignKey:TicketID" json:"-"`
	Model      *EquipmentModel `gorm:"foreignKey:ModelID" json:"-"`
	UploadedBy *User           `gorm:"foreignKey:UploadedByID" json:"uploaded_by,omitempty"`
}

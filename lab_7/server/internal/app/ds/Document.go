package ds

import "time"

// Document — прикреплённый файл (документ) к модели/экземпляру/заявке или к платформе.
// Ровно один владелец (ticket / model / instance) или ни одного (документ платформы).
type Document struct {
	ID uint `gorm:"primaryKey" json:"id"`

	TicketID    *uint  `gorm:"index" json:"ticket_id,omitempty"`
	ModelID     *uint  `gorm:"index" json:"model_id,omitempty"`
	InstanceID  *uint  `gorm:"index" json:"instance_id,omitempty"`
	ObjectKey   string `gorm:"not null;size:512;index" json:"object_key"`
	Filename    string `gorm:"not null;size:255" json:"filename"`
	ContentType string `gorm:"not null;size:128" json:"content_type"`
	Size        int64  `gorm:"not null;check:doc_size_positive,(size >= 0)" json:"size"`
	IsPublic    bool   `gorm:"not null;default:false;index" json:"is_public"`

	UploadedByID *uint  `gorm:"index" json:"uploaded_by_id,omitempty"`
	Comment      string `gorm:"type:text" json:"comment"`

	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`

	URL string `gorm:"-" json:"url,omitempty"`

	Ticket     *Ticket            `gorm:"foreignKey:TicketID" json:"-"`
	Model      *EquipmentModel    `gorm:"foreignKey:ModelID" json:"-"`
	Instance   *EquipmentInstance `gorm:"foreignKey:InstanceID" json:"-"`
	UploadedBy *User              `gorm:"foreignKey:UploadedByID" json:"uploaded_by,omitempty"`
}

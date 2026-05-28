package ds

import (
	"time"
)

type EquipmentStatusHistory struct {
	ID           int               `gorm:"primaryKey" json:"id"`
	InstanceID   int               `gorm:"column:instance_id;not null;index" json:"instance_id"`
	Instance     EquipmentInstance `gorm:"foreignKey:InstanceID" json:"-"`
	FromStatusID *int              `gorm:"column:from_status_id" json:"from_status_id"`
	FromStatus   *EquipmentStatus  `gorm:"foreignKey:FromStatusID" json:"from_status,omitempty"`
	ToStatusID   int               `gorm:"column:to_status_id;not null" json:"to_status_id"`
	ToStatus     EquipmentStatus   `gorm:"foreignKey:ToStatusID" json:"to_status,omitempty"`
	ChangedBy    int               `gorm:"column:changed_by;index" json:"changed_by"`
	Reason       string            `gorm:"type:text" json:"reason"`
	ChangedAt    time.Time         `gorm:"type:timestamptz;not null" json:"changed_at"`
}

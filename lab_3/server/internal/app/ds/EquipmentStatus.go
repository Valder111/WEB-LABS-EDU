package ds

type EquipmentStatus struct {
	ID          int    `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Color       string `gorm:"type:varchar(20)" json:"color"`
	Description string `gorm:"type:text" json:"description"`
	IsSystem    bool   `gorm:"column:is_system;not null;default:false" json:"is_system"`

	Instances []EquipmentInstance `gorm:"foreignKey:StatusID" json:"-"`
}

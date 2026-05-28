package ds

type TicketStatus struct {
	ID        int    `gorm:"primaryKey" json:"id"`
	Code      string `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name      string `gorm:"type:varchar(100);not null" json:"name"`
	Color     string `gorm:"type:varchar(20)" json:"color"`
	SortOrder int    `gorm:"column:sort_order;not null;default:0" json:"sort_order"`

	Tickets []Ticket `gorm:"foreignKey:StatusID" json:"-"`
}

package repository

import (
	"fmt"
	"strings"
)

type Repository struct {
}

func NewRepository() (*Repository, error) {
	return &Repository{}, nil
}

type InventObject struct {
	ID    int
	Title string
	Type  string
	Place string
	Count int
}

type Activity struct {
	Action    string
	Object    string
	Author    string
	Timestamp string
}

type Ticket struct {
	ID          int
	Title       string
	Laborant    string
	Author      string
	CreatedAt   string
	Status      string
	Description string
}

func (r *Repository) GetLastActivities() ([]Activity, error) {
	lastActivities := []Activity{
		{
			Action:    "Добавлен",
			Object:    "Блок питания AeroCool KCAS 1000w",
			Author:    "Беляев И.С.",
			Timestamp: "25.06.2026 10:32",
		},
		{
			Action:    "Удалён",
			Object:    "Мышь Logitech G451",
			Author:    "Смычков И.А.",
			Timestamp: "24.06.2026 11:35",
		},
		{
			Action:    "Удалено",
			Object:    "ИБП SKAT-UPS 800 (x10)",
			Author:    "Беляев И.С.",
			Timestamp: "12.06.2026 10:35",
		},
	}
	if len(lastActivities) == 0 {
		return nil, fmt.Errorf("Массив пустой")
	}
	return lastActivities, nil
}

func (r *Repository) GetInventorys() ([]InventObject, error) {
	inventors := []InventObject{
		{
			ID:    1,
			Title: "ПК XP|G CoolGamer",
			Type:  "персональный компьютер (ПК)",
			Place: "А1, А2",
			Count: 12,
		},
		{
			ID:    2,
			Title: "Бесперебойник SKAT-UPS 800",
			Type:  "бесперебойный источник питания (БИП)",
			Place: "А3",
			Count: 10,
		},
		{
			ID:    3,
			Title: "Монитор Xiaomi 27 IPS 1920x1080 100гц",
			Type:  "компьютерный монитор",
			Place: "А1, А2, А3, А4, А5",
			Count: 20,
		},
	}
	if len(inventors) == 0 {
		return nil, fmt.Errorf("Массив пустой")
	}
	return inventors, nil
}

func (r *Repository) GetTickets() ([]Ticket, error) {
	return []Ticket{
		{
			ID:          1,
			Title:       "Не работает мышь у меня на компе",
			Laborant:    "Киселёв И.М.",
			Author:      "Петров А.М.",
			CreatedAt:   "25.06.2026 14:30",
			Status:      "В работе",
			Description: "Компьютерная мышь не реагирует на движения",
		},
		{
			ID:          2,
			Title:       "Замените картридж, Поляков. Обретите уже совесть, в конце концов!",
			Laborant:    "Поляков Н.В.",
			Author:      "Беляев И.С.",
			CreatedAt:   "24.06.2026 10:15",
			Status:      "Завершён",
			Description: "Закончился тонер в принтере HP LaserJet",
		},
	}, nil
}

func (r *Repository) CreateTicket(ticket Ticket) error {
	return nil
}

func (r *Repository) GetInventory(id int) (InventObject, error) {
	inventors, err := r.GetInventorys()
	if err != nil {
		return InventObject{}, err
	}
	for _, inventory := range inventors {
		if inventory.ID == id {
			return inventory, nil
		}
	}
	return InventObject{}, fmt.Errorf("объект инвентаря не найден")
}

func (r *Repository) GetInventorysByTitle(title string) ([]InventObject, error) {
	inventorys, err := r.GetInventorys()
	if err != nil {
		return []InventObject{}, err
	}

	var result []InventObject
	for _, inventory := range inventorys {
		if strings.Contains(strings.ToLower(inventory.Title), strings.ToLower(title)) {
			result = append(result, inventory)
		}
	}
	return result, nil
}

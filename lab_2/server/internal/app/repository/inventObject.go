package repository

import (
	"fmt"
	"invent-web-app/internal/app/ds"
	"strings"
)

func (r *Repository) GetInventorys() ([]ds.InventObject, error) {
	var inventors []ds.InventObject
	err := r.db.Find(&inventors).Error
	if err != nil {
		return nil, err
	}
	if len(inventors) == 0 {
		return nil, fmt.Errorf("Массив пустой")
	}
	return inventors, nil
}

func (r *Repository) GetInventory(id int) (ds.InventObject, error) {
	inventors, err := r.GetInventorys()
	if err != nil {
		return ds.InventObject{}, err
	}
	for _, inventory := range inventors {
		if inventory.ID == id {
			return inventory, nil
		}
	}
	return ds.InventObject{}, fmt.Errorf("объект инвентаря не найден")
}

func (r *Repository) GetInventorysByTitle(title string) ([]ds.InventObject, error) {
	inventorys, err := r.GetInventorys()
	if err != nil {
		return []ds.InventObject{}, err
	}

	var result []ds.InventObject
	for _, inventory := range inventorys {
		if strings.Contains(strings.ToLower(inventory.Title), strings.ToLower(title)) {
			result = append(result, inventory)
		}
	}
	return result, nil
}

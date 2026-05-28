package repository

import (
	"context"

	"invent-web-app/internal/app/ds"
)

func (r *Repository) TicketItemCreate(ctx context.Context, item *ds.TicketItem) error {
	return r.DB.WithContext(ctx).Create(item).Error
}

func (r *Repository) TicketItemPreloadFull(ctx context.Context, id uint) (*ds.TicketItem, error) {
	var item ds.TicketItem
	if err := r.DB.WithContext(ctx).
		Preload("Model").
		Preload("Model.Type").
		Preload("Instance").
		Preload("Instance.Model").
		Preload("Instance.Model.Type").
		First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) TicketItemFindByTicketAndInstance(ctx context.Context, ticketID, instanceID uint) (*ds.TicketItem, error) {
	var exists ds.TicketItem
	if err := r.DB.WithContext(ctx).Where("ticket_id = ? AND instance_id = ?", ticketID, instanceID).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) TicketItemFindConsumableRow(ctx context.Context, ticketID, modelID uint) (*ds.TicketItem, error) {
	var exists ds.TicketItem
	if err := r.DB.WithContext(ctx).Where("ticket_id = ? AND model_id = ? AND instance_id IS NULL", ticketID, modelID).First(&exists).Error; err != nil {
		return nil, err
	}
	return &exists, nil
}

func (r *Repository) TicketItemGetByTicketAndInstance(ctx context.Context, ticketID, instanceID uint) (*ds.TicketItem, error) {
	var item ds.TicketItem
	if err := r.DB.WithContext(ctx).Where("ticket_id = ? AND instance_id = ?", ticketID, instanceID).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) TicketItemGetByTicketAndItemID(ctx context.Context, ticketID, itemID uint) (*ds.TicketItem, error) {
	var item ds.TicketItem
	if err := r.DB.WithContext(ctx).Where("id = ? AND ticket_id = ?", itemID, ticketID).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) TicketItemDelete(ctx context.Context, item *ds.TicketItem) error {
	return r.DB.WithContext(ctx).Delete(item).Error
}

func (r *Repository) TicketItemUpdateByModel(ctx context.Context, item *ds.TicketItem, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(item).Updates(updates).Error
}

func (r *Repository) EquipmentInstanceGetActive(ctx context.Context, id uint) (*ds.EquipmentInstance, error) {
	var instance ds.EquipmentInstance
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&instance).Error; err != nil {
		return nil, err
	}
	return &instance, nil
}

func (r *Repository) ModelGetActiveForTicket(ctx context.Context, id uint) (*ds.EquipmentModel, error) {
	var model ds.EquipmentModel
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *Repository) TicketItemReloadFull(ctx context.Context, id uint) (*ds.TicketItem, error) {
	var item ds.TicketItem
	if err := r.DB.WithContext(ctx).
		Preload("Model").
		Preload("Model.Type").
		Preload("Instance").
		Preload("Instance.Model").
		Preload("Instance.Model.Type").
		First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

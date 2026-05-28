package repository

import (
	"context"
	"errors"
	"time"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

var (
	ErrTicketNotCreator               = errors.New("ticket_not_creator")
	ErrTicketNotDraft                 = errors.New("ticket_not_draft")
	ErrTicketInvalidStatusForComplete = errors.New("ticket_invalid_status_complete")
	ErrTicketAcceptConflict           = errors.New("ticket_accept_conflict")
	ErrTicketNotAccepted              = errors.New("ticket_not_accepted")
	ErrTicketWrongAssignee            = errors.New("ticket_wrong_assignee")
)

func (r *Repository) TicketCreate(ctx context.Context, t *ds.Ticket) error {
	return r.DB.WithContext(ctx).Create(t).Error
}

func (r *Repository) TicketPreloadAuthorLaborant(ctx context.Context, id uint) (*ds.Ticket, error) {
	var ticket ds.Ticket
	if err := r.DB.WithContext(ctx).
		Preload("Author").
		Preload("Laborant").
		First(&ticket, id).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *Repository) TicketsQueryList(ctx context.Context, status string, authorID *uint, laborantID, tType string) *gorm.DB {
	q := r.DB.WithContext(ctx).Model(&ds.Ticket{}).
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email")
		}).
		Preload("Laborant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).
		Where("is_active = ?", true)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if authorID != nil {
		q = q.Where("author_id = ?", *authorID)
	}
	if laborantID != "" {
		q = q.Where("laborant_id = ?", laborantID)
	}
	if tType != "" {
		q = q.Where("type = ?", tType)
	}
	return q
}

// TicketsQueryListLaborantDefault — заявки для лаборанта: все свои (любой статус) и очередь in_progress (без исполнителя или назначенные на него).
func (r *Repository) TicketsQueryListLaborantDefault(ctx context.Context, status, tType string, laborantUserID uint) *gorm.DB {
	q := r.DB.WithContext(ctx).Model(&ds.Ticket{}).
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email")
		}).
		Preload("Laborant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).
		Where("is_active = ?", true).
		Where("(author_id = ? OR (status = ? AND (laborant_id IS NULL OR laborant_id = ?)))",
			laborantUserID, "in_progress", laborantUserID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if tType != "" {
		q = q.Where("type = ?", tType)
	}
	return q
}

func (r *Repository) TicketGetFull(ctx context.Context, id uint) (*ds.Ticket, error) {
	var ticket ds.Ticket
	err := r.DB.WithContext(ctx).
		Preload("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "email")
		}).
		Preload("Laborant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).
		Preload("Items").
		Preload("Items.Model").
		Preload("Items.Model.Type").
		Preload("Items.Instance").
		Preload("Items.Instance.Model").
		Preload("Items.Instance.Model.Type").
		Where("id = ? AND is_active = ?", id, true).
		First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *Repository) TicketGetActive(ctx context.Context, id uint) (*ds.Ticket, error) {
	var ticket ds.Ticket
	if err := r.DB.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *Repository) TicketFirstByID(ctx context.Context, id uint) (*ds.Ticket, error) {
	var ticket ds.Ticket
	if err := r.DB.WithContext(ctx).First(&ticket, id).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *Repository) TicketHardDeleteTransaction(ctx context.Context, ticketID uint) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("ticket_id = ?", ticketID).Delete(&ds.Document{}).Error; err != nil {
			return err
		}
		if err := tx.Where("ticket_id = ?", ticketID).Delete(&ds.TicketItem{}).Error; err != nil {
			return err
		}
		res := tx.Unscoped().Where("id = ?", ticketID).Delete(&ds.Ticket{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *Repository) TicketUpdateByModel(ctx context.Context, ticket *ds.Ticket, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(ticket).Updates(updates).Error
}

func (r *Repository) TicketFormTransaction(ctx context.Context, id uint, authorID uint) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ticket ds.Ticket
		if err := tx.WithContext(ctx).Preload("Items").Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
			return err
		}
		if ticket.AuthorID != authorID {
			return ErrTicketNotCreator
		}
		if ticket.Status != "draft" {
			return ErrTicketNotDraft
		}
		return tx.Model(&ticket).Updates(map[string]interface{}{
			"status":     "in_progress",
			"updated_at": now,
		}).Error
	})
}

func (r *Repository) TicketAcceptTransaction(ctx context.Context, id uint, laborantID uint) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).Model(&ds.Ticket{}).
			Where("id = ? AND is_active = ? AND status = ? AND laborant_id IS NULL", id, true, "in_progress").
			Updates(map[string]interface{}{
				"laborant_id": laborantID,
				"updated_at":  now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketAcceptConflict
		}
		return nil
	})
}

// TicketCompleteTransaction завершает заявку. Не-админ должен быть назначенным исполнителем.
func (r *Repository) TicketCompleteTransaction(ctx context.Context, id uint, actorID uint, admin bool) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ticket ds.Ticket
		if err := tx.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&ticket).Error; err != nil {
			return err
		}
		if ticket.Status != "in_progress" {
			return ErrTicketInvalidStatusForComplete
		}
		if !admin {
			if ticket.LaborantID == nil {
				return ErrTicketNotAccepted
			}
			if *ticket.LaborantID != actorID {
				return ErrTicketWrongAssignee
			}
		}
		finalLaborant := actorID
		if ticket.LaborantID != nil {
			finalLaborant = *ticket.LaborantID
		}
		return tx.Model(&ticket).Updates(map[string]interface{}{
			"status":      "done",
			"laborant_id": finalLaborant,
			"updated_at":  now,
		}).Error
	})
}

func (r *Repository) TicketRejectUpdate(ctx context.Context, ticket *ds.Ticket, laborantID uint) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Model(ticket).Updates(map[string]interface{}{
			"status":      "cancelled",
			"laborant_id": laborantID,
			"updated_at":  now,
		}).Error
	})
}

func (r *Repository) TicketDeleteTransaction(ctx context.Context, ticket *ds.Ticket) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("ticket_id = ?", ticket.ID).Delete(&ds.TicketItem{}).Error; err != nil {
			return err
		}
		return tx.Model(ticket).Updates(map[string]interface{}{
			"is_active":  false,
			"updated_at": now,
		}).Error
	})
}

func (r *Repository) TicketCancelUpdate(ctx context.Context, ticket *ds.Ticket) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Model(ticket).Updates(map[string]interface{}{
		"status":     "cancelled",
		"updated_at": now,
	}).Error
}

func (r *Repository) TicketPreloadFullAfterForm(ctx context.Context, id uint) (*ds.Ticket, error) {
	var updated ds.Ticket
	err := r.DB.WithContext(ctx).
		Preload("Author").
		Preload("Laborant").
		Preload("Items").
		Preload("Items.Model").
		Preload("Items.Model.Type").
		Preload("Items.Instance").
		Preload("Items.Instance.Model").
		Preload("Items.Instance.Model.Type").
		First(&updated, id).Error
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

package repository

import (
	"context"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

func documentPreload(db *gorm.DB) *gorm.DB {
	return db.Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") })
}

func (r *Repository) DocumentCreate(ctx context.Context, d *ds.Document) error {
	return r.DB.WithContext(ctx).Create(d).Error
}

// DocumentFilenamesByObjectKeys — имена файлов из БД для ключей MinIO (последняя запись при дубликатах).
func (r *Repository) DocumentFilenamesByObjectKeys(ctx context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string)
	if len(keys) == 0 {
		return out, nil
	}
	type row struct {
		ObjectKey string
		Filename  string
	}
	var rows []row
	err := r.DB.WithContext(ctx).Model(&ds.Document{}).
		Select("object_key", "filename").
		Where("object_key IN ?", keys).
		Order("id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ObjectKey != "" && r.Filename != "" {
			out[r.ObjectKey] = r.Filename
		}
	}
	return out, nil
}

func (r *Repository) DocumentUpdateByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.Document{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) DocumentDelete(ctx context.Context, doc *ds.Document) error {
	return r.DB.WithContext(ctx).Delete(doc).Error
}

func (r *Repository) isPlatformWhere() string {
	return "ticket_id IS NULL AND model_id IS NULL AND instance_id IS NULL"
}

func (r *Repository) DocumentsListForTicket(ctx context.Context, ticketID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("ticket_id = ?", ticketID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForTicketPublic(ctx context.Context, ticketID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("ticket_id = ? AND is_public = TRUE", ticketID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForTicketVisible(ctx context.Context, ticketID, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("ticket_id = ?", ticketID).
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentObjectKeysByTicketID(ctx context.Context, ticketID uint) ([]string, error) {
	var keys []string
	err := r.DB.WithContext(ctx).Model(&ds.Document{}).Where("ticket_id = ?", ticketID).Pluck("object_key", &keys).Error
	return keys, err
}

func (r *Repository) DocumentsListForModel(ctx context.Context, modelID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("model_id = ?", modelID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForModelPublic(ctx context.Context, modelID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("model_id = ? AND is_public = TRUE", modelID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForModelVisible(ctx context.Context, modelID, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("model_id = ?", modelID).
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForInstance(ctx context.Context, instanceID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("instance_id = ?", instanceID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForInstancePublic(ctx context.Context, instanceID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("instance_id = ? AND is_public = TRUE", instanceID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForInstanceVisible(ctx context.Context, instanceID, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("instance_id = ?", instanceID).
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListPlatform(ctx context.Context) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where(r.isPlatformWhere()).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListPlatformVisible(ctx context.Context, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where(r.isPlatformWhere()).
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListPlatformPublicUnattached(ctx context.Context) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where(r.isPlatformWhere() + " AND is_public = TRUE").
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentGetForTicket(ctx context.Context, ticketID, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("id = ? AND ticket_id = ?", docID, ticketID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentGetForModel(ctx context.Context, modelID, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("id = ? AND model_id = ?", docID, modelID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentGetForInstance(ctx context.Context, instanceID, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("id = ? AND instance_id = ?", docID, instanceID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentGetPlatform(ctx context.Context, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("id = ? AND "+r.isPlatformWhere(), docID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentGetByID(ctx context.Context, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).Scopes(documentPreload).
		Where("id = ?", docID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentDetachToPlatform(ctx context.Context, docID uint) error {
	return r.DB.WithContext(ctx).Model(&ds.Document{}).Where("id = ?", docID).Updates(map[string]interface{}{
		"ticket_id":   nil,
		"model_id":    nil,
		"instance_id": nil,
	}).Error
}

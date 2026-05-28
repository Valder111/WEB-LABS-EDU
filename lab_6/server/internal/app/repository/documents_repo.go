package repository

import (
	"context"

	"invent-web-app/internal/app/ds"

	"gorm.io/gorm"
)

func (r *Repository) DocumentCreate(ctx context.Context, d *ds.Document) error {
	return r.DB.WithContext(ctx).Create(d).Error
}

func (r *Repository) DocumentsListForTicket(ctx context.Context, ticketID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("ticket_id = ?", ticketID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentObjectKeysByTicketID(ctx context.Context, ticketID uint) ([]string, error) {
	var keys []string
	err := r.DB.WithContext(ctx).Model(&ds.Document{}).Where("ticket_id = ?", ticketID).Pluck("object_key", &keys).Error
	return keys, err
}

func (r *Repository) DocumentsListForTicketVisible(ctx context.Context, ticketID, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("ticket_id = ?", ticketID).
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForModel(ctx context.Context, modelID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("model_id = ?", modelID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListForModelVisible(ctx context.Context, modelID, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("model_id = ?", modelID).
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListPlatform(ctx context.Context) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("ticket_id IS NULL AND model_id IS NULL").
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentsListPlatformVisible(ctx context.Context, viewerID uint) ([]ds.Document, error) {
	var docs []ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("ticket_id IS NULL AND model_id IS NULL").
		Where("(is_public = TRUE) OR (uploaded_by_id = ?)", viewerID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *Repository) DocumentGetForTicket(ctx context.Context, ticketID, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("id = ? AND ticket_id = ?", docID, ticketID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentUpdateByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.DB.WithContext(ctx).Model(&ds.Document{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) DocumentGetPlatform(ctx context.Context, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("id = ? AND ticket_id IS NULL AND model_id IS NULL", docID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentGetForModel(ctx context.Context, modelID, docID uint) (*ds.Document, error) {
	var doc ds.Document
	err := r.DB.WithContext(ctx).
		Preload("UploadedBy", func(db *gorm.DB) *gorm.DB { return db.Select("id", "username", "email") }).
		Where("id = ? AND model_id = ?", docID, modelID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *Repository) DocumentDelete(ctx context.Context, doc *ds.Document) error {
	return r.DB.WithContext(ctx).Delete(doc).Error
}

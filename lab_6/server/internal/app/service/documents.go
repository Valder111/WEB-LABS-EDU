package service

import (
	"context"
	"strings"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"

	"github.com/sirupsen/logrus"
)

func (s *Service) requireLaborantOrManager(c *Caller) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleLaborant, actor.RoleInventoryManager) {
		return apperr.Forbidden("Недостаточно прав")
	}
	return nil
}

func (s *Service) isStaff(c *Caller) bool {
	if c == nil {
		return false
	}
	return actor.HasRole(c.Role, actor.RoleLaborant, actor.RoleInventoryManager)
}

func canDeletePlatformDocument(c *Caller, doc *ds.Document) bool {
	if c == nil || c.ID == 0 || doc == nil {
		return false
	}
	if actor.HasRole(c.Role, actor.RoleLaborant, actor.RoleInventoryManager) {
		return true
	}
	if doc.UploadedByID != nil && *doc.UploadedByID == c.ID {
		return true
	}
	return false
}

// --- Platform documents (без привязки к сущности) ---

func (s *Service) PlatformDocumentsList(ctx context.Context, c *Caller) ([]ds.Document, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	var (
		docs []ds.Document
		err  error
	)
	if s.isStaff(c) {
		docs, err = s.repo.DocumentsListPlatform(ctx)
	} else {
		docs, err = s.repo.DocumentsListPlatformVisible(ctx, c.ID)
	}
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, docs)
	return docs, nil
}

func (s *Service) PlatformDocumentAttach(ctx context.Context, c *Caller, req *request.DocumentAttachRequest) (*ds.Document, error) {
	if err := s.requireLaborantOrManager(c); err != nil {
		return nil, err
	}
	now := time.Now()
	uid := c.ID
	isPublic := false
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}
	doc := &ds.Document{
		TicketID:     nil,
		ModelID:      nil,
		ObjectKey:    strings.TrimSpace(req.ObjectKey),
		Filename:     strings.TrimSpace(req.Filename),
		ContentType:  strings.TrimSpace(req.ContentType),
		Size:         req.Size,
		IsPublic:     isPublic,
		UploadedByID: &uid,
		Comment:      req.Comment,
		CreatedAt:    now,
	}
	if err := s.repo.DocumentCreate(ctx, doc); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "platform",
		EntityID:   nil,
		Activity:   "document_attach",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	s.repo.HydrateImgURLs(ctx, doc)
	return doc, nil
}

func (s *Service) PlatformDocumentDelete(ctx context.Context, c *Caller, docID uint) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	doc, err := s.repo.DocumentGetPlatform(ctx, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("DOC_NOT_FOUND", "Документ не найден", "doc_id")
		}
		return err
	}
	if !canDeletePlatformDocument(c, doc) {
		return apperr.Forbidden("Недостаточно прав")
	}
	objectKey := doc.ObjectKey
	if err := s.repo.DocumentDelete(ctx, doc); err != nil {
		return err
	}
	if err := s.repo.StorageRemove(ctx, objectKey); err != nil {
		logrus.WithError(err).WithField("object_key", objectKey).Warn("platform_document_minio_remove_failed")
	}
	uid := c.ID
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "platform",
		EntityID:   nil,
		Activity:   "document_delete",
		Type:       "documents",
		Comment:    objectKey,
		CreatedAt:  time.Now(),
	})
	return nil
}

func (s *Service) PlatformDocumentAccessUpdate(ctx context.Context, c *Caller, docID uint, req *request.DocumentAccessUpdateRequest) (*ds.Document, error) {
	if err := s.requireLaborantOrManager(c); err != nil {
		return nil, err
	}
	doc, err := s.repo.DocumentGetPlatform(ctx, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("DOC_NOT_FOUND", "Документ не найден", "doc_id")
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if req.IsPublic != nil {
		updates["is_public"] = *req.IsPublic
	}
	if len(updates) > 0 {
		if err := s.repo.DocumentUpdateByID(ctx, doc.ID, updates); err != nil {
			return nil, err
		}
	}
	uid := c.ID
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "platform",
		EntityID:   nil,
		Activity:   "document_access_update",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	updated, err := s.repo.DocumentGetPlatform(ctx, docID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, updated)
	return updated, nil
}

func (s *Service) TicketDocumentsList(ctx context.Context, c *Caller, ticketID uint) ([]ds.Document, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	// Проверяем, что тикет существует и активен (доступ к нему уже регулируется вашими правилами выше по API).
	if _, err := s.repo.TicketGetActive(ctx, ticketID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	var (
		docs []ds.Document
		err  error
	)
	if s.isStaff(c) {
		docs, err = s.repo.DocumentsListForTicket(ctx, ticketID)
	} else {
		docs, err = s.repo.DocumentsListForTicketVisible(ctx, ticketID, c.ID)
	}
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, docs) // заполняет URL для Document (ObjectKey)
	return docs, nil
}

func (s *Service) TicketDocumentAttach(ctx context.Context, c *Caller, ticketID uint, req *request.DocumentAttachRequest) (*ds.Document, error) {
	if err := s.requireLaborantOrManager(c); err != nil {
		return nil, err
	}
	if _, err := s.repo.TicketGetActive(ctx, ticketID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	now := time.Now()
	uid := c.ID
	isPublic := false
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}
	doc := &ds.Document{
		TicketID:     &ticketID,
		ModelID:      nil,
		ObjectKey:    strings.TrimSpace(req.ObjectKey),
		Filename:     strings.TrimSpace(req.Filename),
		ContentType:  strings.TrimSpace(req.ContentType),
		Size:         req.Size,
		IsPublic:     isPublic,
		UploadedByID: &uid,
		Comment:      req.Comment,
		CreatedAt:    now,
	}
	if err := s.repo.DocumentCreate(ctx, doc); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "ticket",
		EntityID:   &ticketID,
		TicketID:   &ticketID,
		Activity:   "document_attach",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	s.repo.HydrateImgURLs(ctx, doc)
	return doc, nil
}

func (s *Service) TicketDocumentAccessUpdate(ctx context.Context, c *Caller, ticketID, docID uint, req *request.DocumentAccessUpdateRequest) (*ds.Document, error) {
	if err := s.requireLaborantOrManager(c); err != nil {
		return nil, err
	}
	if _, err := s.repo.TicketGetActive(ctx, ticketID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	doc, err := s.repo.DocumentGetForTicket(ctx, ticketID, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("DOC_NOT_FOUND", "Документ не найден", "doc_id")
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if req.IsPublic != nil {
		updates["is_public"] = *req.IsPublic
	}
	if len(updates) > 0 {
		if err := s.repo.DocumentUpdateByID(ctx, doc.ID, updates); err != nil {
			return nil, err
		}
	}
	uid := c.ID
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "ticket",
		EntityID:   &ticketID,
		TicketID:   &ticketID,
		Activity:   "document_access_update",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	updated, err := s.repo.DocumentGetForTicket(ctx, ticketID, docID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, updated)
	return updated, nil
}

func (s *Service) TicketDocumentDelete(ctx context.Context, c *Caller, ticketID, docID uint) error {
	if err := s.requireLaborantOrManager(c); err != nil {
		return err
	}
	if _, err := s.repo.TicketGetActive(ctx, ticketID); err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return err
	}
	doc, err := s.repo.DocumentGetForTicket(ctx, ticketID, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("DOC_NOT_FOUND", "Документ не найден", "doc_id")
		}
		return err
	}
	if err := s.repo.DocumentDelete(ctx, doc); err != nil {
		return err
	}
	uid := c.ID
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "ticket",
		EntityID:   &ticketID,
		TicketID:   &ticketID,
		Activity:   "document_delete",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	return nil
}

func (s *Service) ModelDocumentsList(ctx context.Context, c *Caller, modelID uint) ([]ds.Document, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if _, err := s.repo.ModelGetActive(ctx, modelID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена", "model_id")
		}
		return nil, err
	}
	var (
		docs []ds.Document
		err  error
	)
	if s.isStaff(c) {
		docs, err = s.repo.DocumentsListForModel(ctx, modelID)
	} else {
		docs, err = s.repo.DocumentsListForModelVisible(ctx, modelID, c.ID)
	}
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, docs)
	return docs, nil
}

func (s *Service) ModelDocumentAttach(ctx context.Context, c *Caller, modelID uint, req *request.DocumentAttachRequest) (*ds.Document, error) {
	if err := s.requireLaborantOrManager(c); err != nil {
		return nil, err
	}
	if _, err := s.repo.ModelGetActive(ctx, modelID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена", "model_id")
		}
		return nil, err
	}
	now := time.Now()
	uid := c.ID
	isPublic := false
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}
	doc := &ds.Document{
		TicketID:     nil,
		ModelID:      &modelID,
		ObjectKey:    strings.TrimSpace(req.ObjectKey),
		Filename:     strings.TrimSpace(req.Filename),
		ContentType:  strings.TrimSpace(req.ContentType),
		Size:         req.Size,
		IsPublic:     isPublic,
		UploadedByID: &uid,
		Comment:      req.Comment,
		CreatedAt:    now,
	}
	if err := s.repo.DocumentCreate(ctx, doc); err != nil {
		return nil, err
	}
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "model",
		EntityID:   &modelID,
		ModelID:    &modelID,
		Activity:   "document_attach",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	s.repo.HydrateImgURLs(ctx, doc)
	return doc, nil
}

func (s *Service) ModelDocumentAccessUpdate(ctx context.Context, c *Caller, modelID, docID uint, req *request.DocumentAccessUpdateRequest) (*ds.Document, error) {
	if err := s.requireLaborantOrManager(c); err != nil {
		return nil, err
	}
	if _, err := s.repo.ModelGetActive(ctx, modelID); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена", "model_id")
		}
		return nil, err
	}
	doc, err := s.repo.DocumentGetForModel(ctx, modelID, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("DOC_NOT_FOUND", "Документ не найден", "doc_id")
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if req.IsPublic != nil {
		updates["is_public"] = *req.IsPublic
	}
	if len(updates) > 0 {
		if err := s.repo.DocumentUpdateByID(ctx, doc.ID, updates); err != nil {
			return nil, err
		}
	}
	uid := c.ID
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "model",
		EntityID:   &modelID,
		ModelID:    &modelID,
		Activity:   "document_access_update",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	updated, err := s.repo.DocumentGetForModel(ctx, modelID, docID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, updated)
	return updated, nil
}

func (s *Service) ModelDocumentDelete(ctx context.Context, c *Caller, modelID, docID uint) error {
	if err := s.requireLaborantOrManager(c); err != nil {
		return err
	}
	if _, err := s.repo.ModelGetActive(ctx, modelID); err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена", "model_id")
		}
		return err
	}
	doc, err := s.repo.DocumentGetForModel(ctx, modelID, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return apperr.NotFound("DOC_NOT_FOUND", "Документ не найден", "doc_id")
		}
		return err
	}
	if err := s.repo.DocumentDelete(ctx, doc); err != nil {
		return err
	}
	uid := c.ID
	_ = s.repo.ActivityLogCreate(ctx, &ds.ActivityLog{
		UserID:     &uid,
		EntityType: "model",
		EntityID:   &modelID,
		ModelID:    &modelID,
		Activity:   "document_delete",
		Type:       "documents",
		Comment:    doc.ObjectKey,
		CreatedAt:  time.Now(),
	})
	return nil
}

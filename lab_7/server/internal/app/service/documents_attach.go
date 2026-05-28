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
)

func requireInventoryManagerOrAdmin(c *Caller) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleInventoryManager, actor.RoleAdmin) {
		return apperr.Forbidden("Только администратор или заведующий инвентарём может управлять привязкой документов")
	}
	return nil
}

func queryPublicOnly(raw string) bool {
	t := strings.TrimSpace(raw)
	return strings.EqualFold(t, "true") || t == "1"
}

func (s *Service) validatePlatformDocumentForLink(doc *ds.Document) error {
	if doc == nil {
		return apperr.BadRequest("DOC_INVALID", "Документ не найден", "document_id")
	}
	if doc.TicketID != nil || doc.ModelID != nil || doc.InstanceID != nil {
		return apperr.Conflict("DOC_ALREADY_LINKED", "Документ уже привязан к другой сущности")
	}
	if !doc.IsPublic {
		return apperr.BadRequest("DOC_NOT_PUBLIC", "К карточке можно привязать только публичный документ", "document_id")
	}
	return nil
}

func (s *Service) linkPlatformDocument(ctx context.Context, docID uint, updates map[string]interface{}) (*ds.Document, error) {
	doc, err := s.repo.DocumentGetPlatform(ctx, docID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("DOC_NOT_FOUND", "Документ не найден на платформе", "document_id")
		}
		return nil, err
	}
	if err := s.validatePlatformDocumentForLink(doc); err != nil {
		return nil, err
	}
	if err := s.repo.DocumentUpdateByID(ctx, docID, updates); err != nil {
		return nil, err
	}
	return s.repo.DocumentGetByID(ctx, docID)
}

func (s *Service) createEntityDocument(ctx context.Context, c *Caller, req *request.DocumentAttachRequest, ticketID, modelID, instanceID *uint) (*ds.Document, error) {
	if strings.TrimSpace(req.ObjectKey) == "" {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "Укажите object_key или document_id", "object_key")
	}
	if strings.TrimSpace(req.Filename) == "" || strings.TrimSpace(req.ContentType) == "" {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "Укажите filename и content_type", "filename")
	}
	now := time.Now()
	uid := c.ID
	doc := &ds.Document{
		TicketID:     ticketID,
		ModelID:      modelID,
		InstanceID:   instanceID,
		ObjectKey:    strings.TrimSpace(req.ObjectKey),
		Filename:     strings.TrimSpace(req.Filename),
		ContentType:  strings.TrimSpace(req.ContentType),
		Size:         req.Size,
		IsPublic:     true,
		UploadedByID: &uid,
		Comment:      req.Comment,
		CreatedAt:    now,
	}
	if err := s.repo.DocumentCreate(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) detachDocument(ctx context.Context, doc *ds.Document) error {
	return s.repo.DocumentDetachToPlatform(ctx, doc.ID)
}

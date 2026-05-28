package service

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/parseid"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"
)

func (s *Service) TicketCreate(ctx context.Context, c *Caller, req *request.TicketCreateRequest) (*ds.Ticket, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	now := time.Now()
	ticket := &ds.Ticket{
		Type:        req.Type,
		Status:      "draft",
		Name:        req.Name,
		Description: req.Description,
		Comment:     req.Comment,
		AuthorID:    c.ID,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.TicketCreate(ctx, ticket); err != nil {
		return nil, err
	}
	return s.repo.TicketPreloadAuthorLaborant(ctx, ticket.ID)
}

func (s *Service) TicketList(ctx context.Context, c *Caller, status, authorIDStr, laborantID, tType string, panel bool) ([]ds.Ticket, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	var q *gorm.DB
	if c.Role == actor.RoleUser {
		authorFilter := &c.ID
		q = s.repo.TicketsQueryList(ctx, status, authorFilter, laborantID, tType)
	} else if c.Role == actor.RoleLaborant && authorIDStr == "" && laborantID == "" {
		q = s.repo.TicketsQueryListLaborantDefault(ctx, status, tType, c.ID)
	} else if !panel && (c.Role == actor.RoleAdmin || c.Role == actor.RoleInventoryManager) {
		self := c.ID
		authorFilter := &self
		q = s.repo.TicketsQueryList(ctx, status, authorFilter, laborantID, tType)
	} else {
		var authorFilter *uint
		if authorIDStr != "" {
			id, err := parseid.Uint(authorIDStr)
			if err != nil {
				return nil, apperr.BadRequest("INVALID_AUTHOR_ID", "Некорректный author_id", "author_id")
			}
			authorFilter = &id
		}
		q = s.repo.TicketsQueryList(ctx, status, authorFilter, laborantID, tType)
	}
	var tickets []ds.Ticket
	if err := q.Find(&tickets).Error; err != nil {
		return nil, err
	}
	return tickets, nil
}

func ticketVisibleTo(c *Caller, t *ds.Ticket) bool {
	if c == nil {
		return false
	}
	if actor.HasRole(c.Role, actor.RoleAdmin) || actor.HasRole(c.Role, actor.RoleInventoryManager) {
		return true
	}
	if t.AuthorID == c.ID {
		return true
	}
	if actor.HasRole(c.Role, actor.RoleLaborant) {
		if t.LaborantID != nil && *t.LaborantID == c.ID {
			return true
		}
		if t.Status == "in_progress" && t.LaborantID == nil {
			return true
		}
	}
	return false
}

func (s *Service) TicketGet(ctx context.Context, c *Caller, id uint) (*ds.Ticket, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetFull(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	if !ticketVisibleTo(c, ticket) {
		return nil, apperr.Forbidden("Нет доступа к этой заявке")
	}
	return ticket, nil
}

func (s *Service) TicketUpdate(ctx context.Context, c *Caller, id uint, req *request.TicketUpdateRequest) (*ds.Ticket, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может редактировать заявку")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Можно редактировать только черновик")
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}
	if err := s.repo.TicketUpdateByModel(ctx, ticket, updates); err != nil {
		return nil, err
	}
	return s.repo.TicketPreloadAuthorLaborant(ctx, id)
}

func (s *Service) TicketForm(ctx context.Context, c *Caller, id uint) (*ds.Ticket, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	err := s.repo.TicketFormTransaction(ctx, id, c.ID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Заявка не найдена", "id")
		}
		if errors.Is(err, repository.ErrTicketNotCreator) {
			return nil, apperr.Forbidden("Только создатель может сформировать заявку")
		}
		if errors.Is(err, repository.ErrTicketNotDraft) {
			return nil, apperr.Conflict("INVALID_STATUS", "Заявка не в статусе черновика")
		}
		return nil, err
	}
	return s.repo.TicketPreloadFullAfterForm(ctx, id)
}

func (s *Service) TicketAccept(ctx context.Context, c *Caller, id uint) (*ds.Ticket, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleLaborant) {
		return nil, apperr.Forbidden("Только лаборант может принять заявку")
	}
	err := s.repo.TicketAcceptTransaction(ctx, id, c.ID)
	if err != nil {
		if errors.Is(err, repository.ErrTicketAcceptConflict) {
			return nil, apperr.Conflict("CANNOT_ACCEPT", "Заявка недоступна для приёма (уже назначена или неверный статус)")
		}
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	return s.repo.TicketGetFull(ctx, id)
}

func (s *Service) TicketComplete(ctx context.Context, c *Caller, id uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleLaborant) {
		return nil, apperr.Forbidden("Только модератор может завершить заявку")
	}
	err := s.repo.TicketCompleteTransaction(ctx, id, c.ID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Заявка не найдена", "id")
		}
		if errors.Is(err, repository.ErrTicketInvalidStatusForComplete) {
			return nil, apperr.Conflict("INVALID_STATUS", "Недопустимый статус для завершения")
		}
		if errors.Is(err, repository.ErrTicketNotAccepted) {
			return nil, apperr.Conflict("NOT_ACCEPTED", "Сначала примите заявку в работу")
		}
		if errors.Is(err, repository.ErrTicketWrongAssignee) {
			return nil, apperr.Forbidden("Эта заявка назначена другому исполнителю")
		}
		return nil, err
	}
	return map[string]any{"message": "Заявка завершена", "ticket_id": id}, nil
}

func (s *Service) TicketReject(ctx context.Context, c *Caller, id uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleLaborant) {
		return nil, apperr.Forbidden("Только модератор может отклонить заявку")
	}
	ticket, err := s.repo.TicketGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	if ticket.Status != "in_progress" {
		return nil, apperr.Conflict("INVALID_STATUS", "Недопустимый статус для отклонения")
	}
	if ticket.LaborantID == nil {
		return nil, apperr.Conflict("NOT_ACCEPTED", "Сначала примите заявку в работу")
	}
	if *ticket.LaborantID != c.ID {
		return nil, apperr.Forbidden("Эта заявка назначена другому исполнителю")
	}
	if err := s.repo.TicketRejectUpdate(ctx, ticket, c.ID); err != nil {
		return nil, err
	}
	return map[string]any{"message": "Заявка отклонена"}, nil
}

func (s *Service) TicketDelete(ctx context.Context, c *Caller, id uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может удалить заявку")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("CANNOT_DELETE", "Можно удалить только черновик")
	}
	if err := s.repo.TicketDeleteTransaction(ctx, ticket); err != nil {
		return nil, err
	}
	return map[string]any{"message": "Заявка удалена"}, nil
}

func (s *Service) TicketAdminHardDelete(ctx context.Context, c *Caller, id uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleAdmin) {
		return nil, apperr.Forbidden("Только администратор может удалять заявку из БД")
	}
	ticket, err := s.repo.TicketFirstByID(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	if ticket.Status != "done" && ticket.Status != "cancelled" {
		return nil, apperr.Conflict("INVALID_STATUS", "Удалить из БД можно только выполненную или отменённую заявку")
	}
	keys, err := s.repo.DocumentObjectKeysByTicketID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.repo.TicketHardDeleteTransaction(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	for _, k := range keys {
		if err := s.repo.StorageRemove(ctx, k); err != nil {
			logrus.WithError(err).WithField("object_key", k).Warn("ticket_hard_delete_minio_remove_failed")
		}
	}
	return map[string]any{"message": "Заявка безвозвратно удалена", "id": id}, nil
}

func (s *Service) TicketCancel(ctx context.Context, c *Caller, id uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleInventoryManager, actor.RoleAdmin) {
		return nil, apperr.Forbidden("Недостаточно прав")
	}
	ticket, err := s.repo.TicketGetActive(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Заявка не найдена", "id")
		}
		return nil, err
	}
	if ticket.Status == "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Черновик можно удалить, а не отменить")
	}
	if ticket.Status == "done" || ticket.Status == "cancelled" {
		return nil, apperr.Conflict("INVALID_STATUS", "Заявка уже завершена или отменена")
	}
	if err := s.repo.TicketCancelUpdate(ctx, ticket); err != nil {
		return nil, err
	}
	return map[string]any{"message": "Заявка отменена", "ticket_id": id}, nil
}

package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/datacache"
	"invent-web-app/internal/pkg/reportpdf"

	"github.com/sirupsen/logrus"
)

func fileSizeLimitMessage(maxBytes int64) string {
	mb := float64(maxBytes) / (1024 * 1024)
	if mb >= 1 && maxBytes%(1024*1024) == 0 {
		return fmt.Sprintf("Размер файла превышает лимит (%.0f МБ)", mb)
	}
	return fmt.Sprintf("Размер файла превышает лимит (%d байт)", maxBytes)
}

func (s *Service) TicketItemAdd(ctx context.Context, c *Caller, ticketID uint, req *request.TicketItemAddRequest) (*ds.TicketItem, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if req.InstanceID == nil && req.ModelID == nil {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "instance_id or model_id is required", "")
	}
	if req.Quantity < 0 {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "quantity must be >= 0", "quantity")
	}
	if req.Quantity == 0 {
		req.Quantity = 1
	}
	ticket, err := s.repo.TicketGetActive(ctx, ticketID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может добавлять в свою заявку")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Можно добавлять только в черновик")
	}
	now := time.Now()
	var item *ds.TicketItem
	if req.InstanceID != nil {
		if req.Quantity != 1 {
			return nil, apperr.BadRequest("VALIDATION_ERROR", "quantity must be 1 for instance выдачи", "quantity")
		}
		inst, err := s.repo.EquipmentInstanceGetActive(ctx, *req.InstanceID)
		if err != nil {
			if repository.IsRecordNotFound(err) {
				return nil, apperr.NotFound("EQUIPMENT_NOT_FOUND", "Оборудование не найдено или не активно", "instance_id")
			}
			return nil, err
		}
		if _, err := s.repo.TicketItemFindByTicketAndInstance(ctx, ticketID, *req.InstanceID); err == nil {
			return nil, apperr.Conflict("ALREADY_EXISTS", "Этот объект уже добавлен в заявку")
		} else if !repository.IsRecordNotFound(err) {
			return nil, err
		}
		item = &ds.TicketItem{
			TicketID:   ticketID,
			ModelID:    inst.ModelID,
			InstanceID: req.InstanceID,
			Quantity:   1,
			Comment:    req.Comment,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
	} else {
		model, err := s.repo.ModelGetActiveForTicket(ctx, *req.ModelID)
		if err != nil {
			if repository.IsRecordNotFound(err) {
				return nil, apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена или не активна", "model_id")
			}
			return nil, err
		}
		if !model.Is_Consumable {
			return nil, apperr.Conflict("NOT_CONSUMABLE", "Эта модель не является расходником; нужно выдавать конкретный экземпляр")
		}
		if _, err := s.repo.TicketItemFindConsumableRow(ctx, ticketID, *req.ModelID); err == nil {
			return nil, apperr.Conflict("ALREADY_EXISTS", "Этот расходник уже добавлен в заявку")
		} else if !repository.IsRecordNotFound(err) {
			return nil, err
		}
		item = &ds.TicketItem{
			TicketID:   ticketID,
			ModelID:    *req.ModelID,
			InstanceID: nil,
			Quantity:   req.Quantity,
			Comment:    req.Comment,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
	}
	if err := s.repo.TicketItemCreate(ctx, item); err != nil {
		return nil, err
	}
	out, err := s.repo.TicketItemReloadFull(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func (s *Service) TicketItemDelete(ctx context.Context, c *Caller, ticketID, instanceID uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetActive(ctx, ticketID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может удалять из своей заявки")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Можно удалять только из черновика")
	}
	item, err := s.repo.TicketItemGetByTicketAndInstance(ctx, ticketID, instanceID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "equipment_id")
		}
		return nil, err
	}
	if err := s.repo.TicketItemDelete(ctx, item); err != nil {
		return nil, err
	}
	return map[string]any{"message": "Элемент удалён из заявки"}, nil
}

func (s *Service) TicketItemDeleteByID(ctx context.Context, c *Caller, ticketID, itemID uint) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetActive(ctx, ticketID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может удалять из своей заявки")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Можно удалять только из черновика")
	}
	item, err := s.repo.TicketItemGetByTicketAndItemID(ctx, ticketID, itemID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "item_id")
		}
		return nil, err
	}
	if err := s.repo.TicketItemDelete(ctx, item); err != nil {
		return nil, err
	}
	return map[string]any{"message": "Элемент удалён из заявки"}, nil
}

func (s *Service) TicketItemUpdate(ctx context.Context, c *Caller, ticketID, instanceID uint, req *request.TicketItemUpdateRequest) (*ds.TicketItem, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetActive(ctx, ticketID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может изменять свою заявку")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Можно изменять только черновик")
	}
	item, err := s.repo.TicketItemGetByTicketAndInstance(ctx, ticketID, instanceID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "equipment_id")
		}
		return nil, err
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Quantity > 0 {
		updates["quantity"] = req.Quantity
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}
	if len(updates) > 1 {
		if err := s.repo.TicketItemUpdateByModel(ctx, item, updates); err != nil {
			return nil, err
		}
	}
	out, err := s.repo.TicketItemReloadFull(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func (s *Service) TicketItemUpdateByID(ctx context.Context, c *Caller, ticketID, itemID uint, req *request.TicketItemUpdateRequest) (*ds.TicketItem, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	ticket, err := s.repo.TicketGetActive(ctx, ticketID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_NOT_FOUND", "Заявка не найдена", "ticket_id")
		}
		return nil, err
	}
	if ticket.AuthorID != c.ID {
		return nil, apperr.Forbidden("Только создатель может изменять свою заявку")
	}
	if ticket.Status != "draft" {
		return nil, apperr.Conflict("INVALID_STATUS", "Можно изменять только черновик")
	}
	item, err := s.repo.TicketItemGetByTicketAndItemID(ctx, ticketID, itemID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("TICKET_ITEM_NOT_FOUND", "Элемент не найден в этой заявке", "item_id")
		}
		return nil, err
	}
	if item.InstanceID != nil && req.Quantity > 0 && req.Quantity != 1 {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "quantity must be 1 for instance выдачи", "quantity")
	}
	updates := map[string]interface{}{"updated_at": time.Now()}
	if req.Quantity > 0 {
		updates["quantity"] = req.Quantity
	}
	if req.Comment != "" {
		updates["comment"] = req.Comment
	}
	if len(updates) > 1 {
		if err := s.repo.TicketItemUpdateByModel(ctx, item, updates); err != nil {
			return nil, err
		}
	}
	out, err := s.repo.TicketItemReloadFull(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, out)
	return out, nil
}

func parseActivityPagination(limitStr, offsetStr string) (limit, offset int) {
	limit, offset = 50, 0
	if l := strings.TrimSpace(limitStr); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if o := strings.TrimSpace(offsetStr); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}
	return limit, offset
}

func (s *Service) ActivityList(ctx context.Context, limitStr, offsetStr, aType string) ([]ds.ActivityLog, *response.Meta, error) {
	limit, offset := parseActivityPagination(limitStr, offsetStr)
	acts, total, err := s.repo.ActivityFind(ctx, limit, offset, aType)
	if err != nil {
		return nil, nil, err
	}
	page := 1
	if limit > 0 {
		page = offset/limit + 1
	}
	return acts, &response.Meta{Total: int(total), Limit: limit, Page: page}, nil
}

func (s *Service) WriteOffList(ctx context.Context, limitStr, offsetStr string) ([]ds.WriteOff, *response.Meta, error) {
	limit, offset := parseActivityPagination(limitStr, offsetStr)
	items, total, err := s.repo.WriteOffList(ctx, limit, offset)
	if err != nil {
		return nil, nil, err
	}
	s.repo.HydrateImgURLs(ctx, items)
	page := 1
	if limit > 0 {
		page = offset/limit + 1
	}
	return items, &response.Meta{Total: int(total), Limit: limit, Page: page}, nil
}

func (s *Service) WriteOffGet(ctx context.Context, id uint) (*ds.WriteOff, error) {
	item, err := s.repo.WriteOffGetByID(ctx, id)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("NOT_FOUND", "Списание не найдено", "id")
		}
		return nil, err
	}
	s.repo.HydrateImgURLs(ctx, item)
	return item, nil
}

func (s *Service) WriteOffCreate(ctx context.Context, c *Caller, req *request.WriteOffCreateRequest) (*ds.WriteOff, error) {
	if err := s.requireRole(c, "Только заведующий инвентарём или администратор может списывать", actor.RoleInventoryManager); err != nil {
		return nil, err
	}
	if req.ItemID == nil && req.ModelID == nil {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "Передайте item_id (экземпляр) или model_id (расходник)", "")
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	created, err := s.repo.WriteOffCreateInTx(ctx, c.ID, c.Username, req)
	if err != nil {
		return nil, err
	}
	datacache.InvalidateEquipment(ctx)
	s.repo.HydrateImgURLs(ctx, created)
	return created, nil
}

func reportRequireStaffOrLaborant(c *Caller) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleAdmin, actor.RoleInventoryManager, actor.RoleLaborant) {
		return apperr.Forbidden("Недостаточно прав")
	}
	return nil
}

func (s *Service) ReportEquipmentStatus(ctx context.Context, c *Caller) (map[string]any, *response.Meta, error) {
	if err := reportRequireStaffOrLaborant(c); err != nil {
		return nil, nil, err
	}
	key := datacache.KeyReportEquipmentStatus()
	cacheStatus := "miss"
	var payload map[string]any
	if hit, _ := datacache.GetJSON(ctx, key, &payload); hit {
		cacheStatus = "hit"
	} else {
		results, err := s.repo.ReportEquipmentByStatus(ctx)
		if err != nil {
			return nil, nil, err
		}
		payload = map[string]any{
			"report_type": "equipment_by_status",
			"data":        results,
		}
		_ = datacache.SetJSON(ctx, key, payload, datacache.TTLReport())
	}
	return payload, &response.Meta{Cache: cacheStatus}, nil
}

func (s *Service) ReportLaborantLoad(ctx context.Context, c *Caller) (map[string]any, error) {
	if err := reportRequireStaffOrLaborant(c); err != nil {
		return nil, err
	}
	results, err := s.repo.ReportLaborantLoad(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"report_type": "laborant_workload",
		"data":        results,
	}, nil
}

func (s *Service) ReportEquipmentStatusPDF(ctx context.Context, c *Caller) ([]byte, error) {
	if err := reportRequireStaffOrLaborant(c); err != nil {
		return nil, err
	}
	results, err := s.repo.ReportEquipmentByStatus(ctx)
	if err != nil {
		return nil, err
	}
	st := make([]string, len(results))
	co := make([]int, len(results))
	for i, r := range results {
		st[i] = r.Status
		co[i] = r.Count
	}
	return reportpdf.EquipmentByStatusPDF("Equipment by status", st, co)
}

func (s *Service) ReportLaborantLoadPDF(ctx context.Context, c *Caller) ([]byte, error) {
	if err := reportRequireStaffOrLaborant(c); err != nil {
		return nil, err
	}
	results, err := s.repo.ReportLaborantLoad(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]uint, len(results))
	un := make([]string, len(results))
	dn := make([]int, len(results))
	cn := make([]int, len(results))
	for i, r := range results {
		ids[i] = r.UserID
		un[i] = r.Username
		dn[i] = r.DoneCount
		cn[i] = r.CancelledCount
	}
	return reportpdf.LaborantLoadPDF("Laborant workload", ids, un, dn, cn)
}

func (s *Service) FileUpload(ctx context.Context, c *Caller, prefix, filename string, size int64, contentType string, rdr io.Reader) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if s.repo.Storage == nil {
		return nil, errors.New("storage not configured")
	}
	if err := s.uploadLimits.ValidateUpload(prefix, contentType, size); err != nil {
		max := s.uploadLimits.MaxBytesForUpload(prefix, contentType)
		logrus.WithFields(logrus.Fields{
			"user_id":      c.ID,
			"prefix":       prefix,
			"size":         size,
			"max_bytes":    max,
			"content_type": contentType,
		}).Warn("file_upload_rejected_size")
		return nil, apperr.BadRequest("FILE_TOO_LARGE", fileSizeLimitMessage(max), "file")
	}
	key := s.repo.StorageBuildUploadKey(prefix, filename)
	if err := s.repo.StorageUpload(ctx, key, rdr, size, contentType); err != nil {
		return nil, err
	}
	url, _ := s.repo.StoragePresign(ctx, key, 15*time.Minute)
	return map[string]any{"key": key, "url": url}, nil
}

func (s *Service) FilePresign(ctx context.Context, c *Caller, key string, expires time.Duration) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if s.repo.Storage == nil {
		return nil, errors.New("storage not configured")
	}
	if key == "" {
		return nil, apperr.BadRequest("VALIDATION_ERROR", "Не передан key", "key")
	}
	u, err := s.repo.StoragePresign(ctx, key, expires)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"key":     key,
		"url":     u,
		"expires": int(expires.Seconds()),
	}, nil
}

func (s *Service) FileBrowse(ctx context.Context, c *Caller, prefix string, recursive bool, limit int, cursor string) (map[string]any, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleAdmin, actor.RoleLaborant, actor.RoleInventoryManager) {
		return nil, apperr.Forbidden("Недостаточно прав")
	}
	if s.repo.Storage == nil {
		return nil, errors.New("storage not configured")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	items, next, err := s.repo.StorageListObjects(ctx, prefix, recursive, limit, strings.TrimSpace(cursor))
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(items))
	for _, it := range items {
		keys = append(keys, it.Key)
	}
	filenames, err := s.repo.DocumentFilenamesByObjectKeys(ctx, keys)
	if err != nil {
		return nil, err
	}
	outItems := make([]map[string]any, len(items))
	for i, it := range items {
		row := map[string]any{
			"key":           it.Key,
			"size":          it.Size,
			"last_modified": it.LastModified,
			"content_type":  it.ContentType,
		}
		if fn := filenames[it.Key]; fn != "" {
			row["filename"] = fn
		}
		outItems[i] = row
	}
	return map[string]any{
		"items":       outItems,
		"next_cursor": next,
	}, nil
}

// FileDelete удаляет объект из MinIO (админ и лаборант).
func (s *Service) FileDelete(ctx context.Context, c *Caller, key string) error {
	if c == nil || c.ID == 0 {
		return apperr.Unauthorized("Не аутентифицирован")
	}
	if !actor.HasRole(c.Role, actor.RoleAdmin, actor.RoleLaborant) {
		return apperr.Forbidden("Недостаточно прав")
	}
	key = strings.TrimLeft(strings.TrimSpace(key), "/")
	if key == "" {
		return apperr.BadRequest("VALIDATION_ERROR", "Не передан key", "key")
	}
	if s.repo.Storage == nil {
		return errors.New("storage not configured")
	}
	return s.repo.StorageRemove(ctx, key)
}

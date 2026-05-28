package repository

import (
	"errors"
	"time"

	"invent-web-app/internal/api/request"
	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// WriteOffList
// @Summary Список списаний
// @Tags WriteOffs
// @Security BearerAuth
// @Param limit query int false "Лимит записей" default(50)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} response.Response
// @Router /api/writeoffs [get]
func (r *Repository) WriteOffList(ctx *gin.Context) {
	limit := 50
	offset := 0
	if l := ctx.Query("limit"); l != "" {
		if _, err := parseID(l); err == nil {
			limit, _ = parseID(l)
		}
	}
	if o := ctx.Query("offset"); o != "" {
		if _, err := parseID(o); err == nil {
			offset, _ = parseID(o)
		}
	}

	query := r.DB.Model(&ds.WriteOff{}).
		Preload("Item").
		Preload("Item.Model").
		Preload("Item.Model.Type").
		Preload("Model").
		Preload("Model.Type").
		Preload("AuthorizedBy").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	var items []ds.WriteOff
	if err := query.Find(&items).Error; err != nil {
		response.InternalError(ctx, err)
		return
	}

	var total int64
	_ = r.DB.Model(&ds.WriteOff{}).Count(&total)

	r.hydrateImgURLs(ctx.Request.Context(), items)

	response.OK(ctx, items, &response.Meta{
		Total: int(total),
		Limit: limit,
		Page:  offset/limit + 1,
	})
}

// WriteOffGet
// @Summary Получить списание по ID
// @Tags WriteOffs
// @Security BearerAuth
// @Param id path int true "ID списания"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Error
// @Router /api/writeoffs/{id} [get]
func (r *Repository) WriteOffGet(ctx *gin.Context) {
	id, err := parseUintID(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "INVALID_ID", "Некорректный ID", "id")
		return
	}

	var item ds.WriteOff
	if err := r.DB.
		Preload("Item").
		Preload("Item.Model").
		Preload("Item.Model.Type").
		Preload("Model").
		Preload("Model.Type").
		Preload("AuthorizedBy").
		First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(ctx, "NOT_FOUND", "Списание не найдено", "id")
			return
		}
		response.InternalError(ctx, err)
		return
	}
	r.hydrateImgURLs(ctx.Request.Context(), &item)
	response.OK(ctx, item, nil)
}

// WriteOffCreate
// @Summary Списать оборудование/расходник (заведующий/админ)
// @Tags WriteOffs
// @Security BearerAuth
// @Param writeoff body request.WriteOffCreateRequest true "Поля списания"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Error
// @Failure 403 {object} response.Error
// @Failure 404 {object} response.Error
// @Failure 409 {object} response.Error
// @Router /api/writeoffs [post]
func (r *Repository) WriteOffCreate(ctx *gin.Context) {
	a := actor.Get(ctx)
	if a == nil {
		response.Unauthorized(ctx, "Не аутентифицирован")
		return
	}
	if !actor.HasRole(a.Role, actor.RoleInventoryManager) {
		response.Forbidden(ctx, "Только заведующий инвентарём или администратор может списывать")
		return
	}

	var req request.WriteOffCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", err.Error(), "")
		return
	}
	if req.ItemID == nil && req.ModelID == nil {
		response.BadRequest(ctx, "VALIDATION_ERROR", "Передайте item_id (экземпляр) или model_id (расходник)", "")
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	// act_number должен быть уникальным (в DS стоит uniqueIndex, но дадим понятную ошибку)
	var actExists ds.WriteOff
	if err := r.DB.Where("act_number = ?", req.ActNumber).First(&actExists).Error; err == nil {
		response.Conflict(ctx, "ALREADY_EXISTS", "Акт с таким номером уже существует")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.InternalError(ctx, err)
		return
	}

	now := time.Now()
	var created ds.WriteOff

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		var model ds.EquipmentModel
		modelID := uint(0)

		// Списание конкретного экземпляра
		if req.ItemID != nil {
			var inst ds.EquipmentInstance
			if err := tx.Where("id = ? AND is_active = ?", *req.ItemID, true).First(&inst).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					response.NotFound(ctx, "EQUIPMENT_NOT_FOUND", "Оборудование не найдено или уже списано", "item_id")
					return err
				}
				response.InternalError(ctx, err)
				return err
			}
			modelID = inst.ModelID
			if req.ModelID != nil && inst.ModelID != *req.ModelID {
				response.BadRequest(ctx, "MODEL_MISMATCH", "item_id не принадлежит указанной модели", "model_id")
				return errors.New("model mismatch")
			}
			if req.Quantity != 1 {
				response.BadRequest(ctx, "VALIDATION_ERROR", "quantity должен быть 1 для списания экземпляра", "quantity")
				return errors.New("invalid quantity")
			}

			// В проекте "удаление" экземпляров реализовано через is_active=false.
			if err := tx.Model(&inst).Updates(map[string]interface{}{
				"status":     "written_off",
				"is_active":  false,
				"updated_at": now,
			}).Error; err != nil {
				response.InternalError(ctx, err)
				return err
			}
		} else {
			// Списание расходника по модели (уменьшаем count)
			modelID = *req.ModelID
		}

		// Модель должна существовать и быть активной (и для экземпляра, и для расходника)
		if err := tx.Where("id = ? AND is_active = ?", modelID, true).First(&model).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.NotFound(ctx, "MODEL_NOT_FOUND", "Модель не найдена или не активна", "model_id")
				return err
			}
			response.InternalError(ctx, err)
			return err
		}

		if req.ItemID == nil {
			if !model.Is_Consumable {
				response.Conflict(ctx, "NOT_CONSUMABLE", "Эта модель не является расходником; для неё нужно списывать конкретный экземпляр")
				return errors.New("not consumable")
			}
			if model.Count < req.Quantity {
				response.Conflict(ctx, "NOT_ENOUGH", "Недостаточно расходников на складе")
				return errors.New("not enough")
			}
			if err := tx.Model(&model).Updates(map[string]interface{}{
				"count":      model.Count - req.Quantity,
				"updated_at": now,
			}).Error; err != nil {
				response.InternalError(ctx, err)
				return err
			}
		}

		created = ds.WriteOff{
			ItemID:         req.ItemID,
			ModelID:        modelID,
			AuthorizedByID: a.ID,
			Name:           req.Name,
			Reason:         req.Reason,
			ActNumber:      req.ActNumber,
			Quantity:       req.Quantity,
			Comment:        req.Comment,
			CreatedAt:      now,
		}
		if err := tx.Create(&created).Error; err != nil {
			response.InternalError(ctx, err)
			return err
		}

		_ = tx.Create(&ds.ActivityLog{
			UserID:     &a.ID,
			EntityType: "writeoff",
			EntityID:   &created.ID,
			Activity:   "writeoff_create",
			Type:       "writeoffs",
			Comment:    a.Username,
			CreatedAt:  time.Now(),
		}).Error

		return nil
	})
	if err != nil {
		// Ответ уже сформирован внутри transaction (через response.*), если это валидация.
		// Если дошли сюда без ответа (редко) — считаем внутренней ошибкой.
		if !ctx.IsAborted() {
			response.InternalError(ctx, err)
		}
		return
	}

	_ = r.DB.
		Preload("Item").
		Preload("Item.Model").
		Preload("Item.Model.Type").
		Preload("Model").
		Preload("Model.Type").
		Preload("AuthorizedBy").
		First(&created, created.ID)

	response.Created(ctx, created)
}

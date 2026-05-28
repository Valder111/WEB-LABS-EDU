package api

import (
	"strings"

	"invent-web-app/internal/app/handler"
	"invent-web-app/internal/app/handler/rest"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/app/service"
	"invent-web-app/internal/pkg/actor"
	"invent-web-app/internal/pkg/storage"

	"github.com/gin-gonic/gin"
)

type API struct {
	router *gin.Engine
	h      *handler.Handler
	rest   *rest.REST
}

func NewAPI(repo *repository.Repository, frontendPublicURL string, uploadLimits storage.UploadLimits) *API {
	router := gin.New()
	fe := strings.TrimRight(strings.TrimSpace(frontendPublicURL), "/")
	svc := service.New(repo, fe, uploadLimits)
	return &API{
		router: router,
		h:      handler.NewHandler(repo),
		rest:   rest.New(svc),
	}
}

// Register — регистрация маршрутов
func (a *API) Register(router *gin.Engine) {
	api := router.Group("/api", actor.Authenticate())
	{
		// ПОЛЬЗОВАТЕЛИ
		users := api.Group("/users")
		{
			users.POST("/auth", a.rest.UserAuth)
			users.POST("/logout", a.rest.UserLogout)
			users.GET("/me", actor.RequireAuth(), a.rest.UserMe)
			users.PATCH("/me", actor.RequireAuth(), a.rest.UserMePatch)
			users.POST("", actor.RequireAuth(), actor.RequireRoles(actor.RoleAdmin), a.rest.UserCreate)
			users.GET("", actor.RequireAuth(), a.rest.UserList)
			users.GET("/:id", actor.RequireAuth(), a.rest.UserGet)
			users.PATCH("/:id", actor.RequireAuth(), actor.RequireRoles(actor.RoleAdmin), a.rest.UserAdminPatch)
		}

		protected := api.Group("", actor.RequireAuth())

		// ОБОРУДОВАНИЕ
		equipment := protected.Group("/equipment")
		{
			equipment.GET("", a.rest.EquipmentList)
			equipment.GET("/:id/qr-label.pdf", a.rest.EquipmentQRLabelPDF)
			equipment.GET("/:id", a.rest.EquipmentGet)
			equipment.POST("", a.rest.EquipmentCreate)
			equipment.PUT("/:id", a.rest.EquipmentUpdate)
			equipment.DELETE("/:id", a.rest.EquipmentDelete)

			equipment.GET("/:id/docs", a.rest.InstanceDocumentsList)
			equipment.POST("/:id/docs", a.rest.InstanceDocumentAttach)
			equipment.PATCH("/:id/docs/:doc_id", a.rest.InstanceDocumentAccessUpdate)
			equipment.DELETE("/:id/docs/:doc_id", a.rest.InstanceDocumentDelete)
		}

		// МОДЕЛИ
		models := protected.Group("/models")
		{
			models.GET("", a.rest.ModelList)
			models.GET("/:id/qr-labels.pdf", a.rest.ModelQRLabelsPDF)
			models.GET("/:id", a.rest.ModelGet)
			models.POST("", a.rest.ModelCreate)
			models.PUT("/:id", a.rest.ModelUpdate)
			models.DELETE("/:id", a.rest.ModelDelete)

			// Документы к модели (для лаборантов/зав.инвентарём)
			models.GET("/:id/docs", a.rest.ModelDocumentsList)
			models.POST("/:id/docs", a.rest.ModelDocumentAttach)
			models.PATCH("/:id/docs/:doc_id", a.rest.ModelDocumentAccessUpdate)
			models.DELETE("/:id/docs/:doc_id", a.rest.ModelDocumentDelete)
		}

		// ТИПЫ (КАТЕГОРИИ)
		types := protected.Group("/types")
		{
			types.GET("", a.rest.TypeList)
			types.GET("/:id", a.rest.TypeGet)
			types.POST("", a.rest.TypeCreate)
			types.PUT("/:id", a.rest.TypeUpdate)
			types.DELETE("/:id", a.rest.TypeDelete)
		}

		// ЗАЯВКИ
		tickets := protected.Group("/tickets")
		{
			tickets.POST("", a.rest.TicketCreate)
			tickets.GET("", a.rest.TicketList)
			tickets.GET("/:id", a.rest.TicketGet)
			tickets.PUT("/:id", a.rest.TicketUpdate)
			tickets.PUT("/:id/form", a.rest.TicketForm)
			tickets.PUT("/:id/accept", a.rest.TicketAccept)
			tickets.PUT("/:id/complete", a.rest.TicketComplete)
			tickets.PUT("/:id/reject", a.rest.TicketReject)
			tickets.PUT("/:id/cancel", a.rest.TicketCancel)
			tickets.DELETE("/:id/hard", actor.RequireRoles(actor.RoleAdmin), a.rest.TicketAdminHardDelete)
			tickets.DELETE("/:id", a.rest.TicketDelete)

			// Документы к заявке (для лаборантов/зав.инвентарём)
			tickets.GET("/:id/docs", a.rest.TicketDocumentsList)
			tickets.POST("/:id/docs", a.rest.TicketDocumentAttach)
			tickets.PATCH("/:id/docs/:doc_id", a.rest.TicketDocumentAccessUpdate)
			tickets.DELETE("/:id/docs/:doc_id", a.rest.TicketDocumentDelete)
		}

		// ЭЛЕМЕНТЫ ЗАЯВОК
		items := protected.Group("/tickets/:id/items")
		{
			items.POST("", a.rest.TicketItemAdd)
			items.DELETE("/:equipment_id", a.rest.TicketItemDelete)
			items.PUT("/:equipment_id", a.rest.TicketItemUpdate)
			items.DELETE("/by-id/:item_id", a.rest.TicketItemDeleteByID)
			items.PUT("/by-id/:item_id", a.rest.TicketItemUpdateByID)
		}

		// СПИСАНИЯ (админ и заведующий инвентарём)
		writeoffs := protected.Group("/writeoffs", actor.RequireRoles(actor.RoleAdmin, actor.RoleInventoryManager))
		{
			writeoffs.GET("", a.rest.WriteOffList)
			writeoffs.GET("/:id", a.rest.WriteOffGet)
			writeoffs.POST("", a.rest.WriteOffCreate)
		}

		// ЛОКАЦИИ
		locations := protected.Group("/locations")
		{
			locations.GET("", a.rest.LocationList)
			locations.GET("/:id", a.rest.LocationGet)
			locations.POST("", a.rest.LocationCreate)
			locations.PUT("/:id", a.rest.LocationUpdate)
			locations.DELETE("/:id", a.rest.LocationDelete)
		}

		// АКТИВНОСТЬ
		activity := protected.Group("/activity")
		{
			activity.GET("", a.rest.ActivityList)
		}

		// ОТЧЁТЫ (доступ — в service.Report*, см. reportRequireStaffOrLaborant)
		reports := protected.Group("/reports")
		{
			reports.GET("/equipment-status", a.rest.ReportEquipmentStatus)
			reports.GET("/equipment-status.pdf", a.rest.ReportEquipmentStatusPDF)
			reports.GET("/laborant-load", a.rest.ReportLaborantLoad)
			reports.GET("/laborant-load.pdf", a.rest.ReportLaborantLoadPDF)
		}

		// ФАЙЛЫ (MinIO)
		files := protected.Group("/files")
		{
			files.POST("", a.rest.FileUpload)
			files.GET("/browse", a.rest.FileBrowse)
			files.GET("/presign", a.rest.FilePresignGet)
		}
		protected.DELETE("/files", actor.RequireRoles(actor.RoleAdmin, actor.RoleLaborant), a.rest.FileDelete)

		// ДОКУМЕНТЫ ПЛАТФОРМЫ (глобальные, без привязки)
		docs := protected.Group("/docs")
		{
			docs.GET("", a.rest.PlatformDocumentsList)
			docs.GET("/linkable", a.rest.PlatformDocumentsLinkable)
			docs.POST("", a.rest.PlatformDocumentAttach)
			docs.PATCH("/:doc_id", a.rest.PlatformDocumentAccessUpdate)
			docs.DELETE("/:doc_id", a.rest.PlatformDocumentDelete)
		}

		// HEALTH CHECK
		api.GET("/health", a.rest.HealthCheck)
	}
}

func (a *API) GetRouter() *gin.Engine {
	return a.router
}

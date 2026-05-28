package api

import (
	"invent-web-app/internal/app/handler"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/actor"

	"github.com/gin-gonic/gin"
)

type API struct {
	router *gin.Engine
	repo   *repository.Repository
	h      *handler.Handler
}

func NewAPI(repo *repository.Repository) *API {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	return &API{
		router: router,
		repo:   repo,
		h:      handler.NewHandler(repo),
	}
}

// Register — регистрация маршрутов
func (a *API) Register(router *gin.Engine) {
	api := router.Group("/api", actor.Authenticate())
	{
		// ПОЛЬЗОВАТЕЛЬ
		users := api.Group("/users")
		{
			users.POST("/register", a.repo.UserRegister)
			users.POST("/auth", a.repo.UserAuth)
			users.POST("/logout", a.repo.UserLogout)
			users.GET("/me", actor.RequireAuth(), a.repo.UserMe)
			users.GET("", actor.RequireAuth(), a.repo.UserList)
			users.GET("/:id", actor.RequireAuth(), a.repo.UserGet)
		}

		protected := api.Group("", actor.RequireAuth())

		// ОБОРУДОВАНИЕ
		equipment := protected.Group("/equipment")
		{
			equipment.GET("", a.repo.EquipmentList)
			equipment.GET("/:id", a.repo.EquipmentGet)
			equipment.POST("", a.repo.EquipmentCreate)
			equipment.PUT("/:id", a.repo.EquipmentUpdate)
			equipment.DELETE("/:id", a.repo.EquipmentDelete)
		}

		// ЗАЯВКА
		tickets := protected.Group("/tickets")
		{
			tickets.POST("", a.repo.TicketCreate)
			tickets.GET("", a.repo.TicketList)
			tickets.GET("/:id", a.repo.TicketGet)
			tickets.PUT("/:id", a.repo.TicketUpdate)
			tickets.PUT("/:id/form", a.repo.TicketForm)
			tickets.PUT("/:id/complete", a.repo.TicketComplete)
			tickets.PUT("/:id/reject", a.repo.TicketReject)
			tickets.PUT("/:id/cancel", a.repo.TicketCancel)
			tickets.DELETE("/:id", a.repo.TicketDelete)
		}

		// M:M (ЭЛЕМЕНТЫ ЗАЯВКИ)
		items := protected.Group("/tickets/:id/items")
		{
			items.POST("", a.repo.TicketItemAdd)
			items.DELETE("/:equipment_id", a.repo.TicketItemDelete)
			items.PUT("/:equipment_id", a.repo.TicketItemUpdate)
			// Универсальные операции по ID элемента заявки (подходит и для расходников, и для экземпляров)
			items.DELETE("/by-id/:item_id", a.repo.TicketItemDeleteByID)
			items.PUT("/by-id/:item_id", a.repo.TicketItemUpdateByID)
		}

		// СПИСАНИЕ ОБОРУДОВАНИЯ И РАСХОДНИКОВ

		// ЛОКАЦИИ

		// АКТИВНОСТЬ
		activity := protected.Group("/activity")
		{
			activity.GET("", a.repo.ActivityList)
		}

		// ОТЧЁТЫ
		reports := protected.Group("/reports")
		{
			reports.GET("/equipment-status", a.repo.ReportEquipmentStatus)
			reports.GET("/laborant-load", a.repo.ReportLaborantLoad)
		}

		// HEALTH CHECK
		api.GET("/health", a.repo.HealthCheck)
	}
}

func (a *API) GetRouter() *gin.Engine {
	return a.router
}

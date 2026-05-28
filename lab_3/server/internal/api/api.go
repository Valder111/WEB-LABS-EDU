package api

import (
	"invent-web-app/internal/app/handler"
	"invent-web-app/internal/app/repository"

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
	api := router.Group("/api")
	{
		// ПОЛЬЗОВАТЕЛЬ
		users := api.Group("/users")
		{
			users.POST("/register", a.repo.UserRegister)
			users.POST("/auth", a.repo.UserAuth)
			users.POST("/logout", a.repo.UserLogout)
		}

		// ОБОРУДОВАНИЕ
		equipment := api.Group("/equipment")
		{
			equipment.GET("", a.repo.EquipmentList)
			equipment.GET("/:id", a.repo.EquipmentGet)
			equipment.POST("", a.repo.EquipmentCreate) // только admin!
		}

		// ЗАЯВКА
		tickets := api.Group("/tickets")
		{
			tickets.POST("", a.repo.TicketCreate)
			tickets.GET("", a.repo.TicketList)
			tickets.GET("/:id", a.repo.TicketGet)
			tickets.PUT("/:id", a.repo.TicketUpdate)
			tickets.PUT("/:id/form", a.repo.TicketForm)
			tickets.PUT("/:id/complete", a.repo.TicketComplete)
			tickets.PUT("/:id/reject", a.repo.TicketReject)
			tickets.DELETE("/:id", a.repo.TicketDelete)
		}

		// M:M (ЭЛЕМЕНТЫ ЗАЯВКИ)
		items := api.Group("/tickets/:id/items")
		{
			items.POST("", a.repo.TicketItemAdd)
			items.DELETE("/:equipment_id", a.repo.TicketItemDelete)
			items.PUT("/:equipment_id", a.repo.TicketItemUpdate)
		}

		// АКТИВНОСТЬ
		activity := api.Group("/activity")
		{
			activity.GET("", a.repo.ActivityList)
		}

		// ОТЧЁТЫ
		reports := api.Group("/reports")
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

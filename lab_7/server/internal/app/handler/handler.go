package handler

import (
	"github.com/gin-gonic/gin"

	"invent-web-app/internal/app/repository"
)

type Handler struct {
	Repository *repository.Repository
}

func NewHandler(r *repository.Repository) *Handler {
	return &Handler{
		Repository: r,
	}
}

func (h *Handler) RegisterHandler(router *gin.Engine) {
	// HTML-страницы
	//router.GET("/index", h.GetLastActivitys)  // рендер шаблона
	//router.GET("/inventory", h.GetInventorys) // рендер шаблона
	//router.GET("/laborants", h.GetLaborants)  // рендер шаблона
	//router.GET("/create-ticket", h.GetPage)   // форма создания заявки

	// Временное решение для POST-запросов:
	//router.POST("/create-ticket", h.CreateTicket)        // обработка формы создания заявки
	//router.POST("/delete-last-draft", h.CancelLastDraft) // обработка удаления последнего черновика
}

// errorHandler для вывода ошибок (без отдельного logrus: статус уже пишет GinLogger, 5xx — в response.InternalError).
func (h *Handler) errorHandler(ctx *gin.Context, errorStatusCode int, err error) {
	ctx.JSON(errorStatusCode, gin.H{
		"status":      "error",
		"description": err.Error(),
	})
}

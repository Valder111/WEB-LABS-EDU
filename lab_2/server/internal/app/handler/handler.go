package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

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

// RegisterHandler Функция, в которой мы отдельно регистрируем маршруты, чтобы не писать все в одном месте
func (h *Handler) RegisterHandler(router *gin.Engine) {
	router.GET("/index", h.GetLastActivitys)
	router.GET("/inventory", h.GetInventorys)
	router.GET("/inventory/:id", h.GetInventory)
	router.GET("/laborants", h.GetLaborants)
	router.GET("/create-ticket", h.GetPage)

	router.POST("/create-ticket", h.CreateTicket)
	router.POST("/delete-last-draft", h.CancelLastDraft)
}

// RegisterStatic То же самое, что и с маршрутами, регистрируем статику
func (h *Handler) RegisterStatic(router *gin.Engine) {
	router.LoadHTMLGlob("templates/*")
	router.Static("/styles", "./styles")
	router.Static("/static", "./resources")
}

// errorHandler для более удобного вывода ошибок
func (h *Handler) errorHandler(ctx *gin.Context, errorStatusCode int, err error) {
	logrus.Error(err.Error())
	ctx.JSON(errorStatusCode, gin.H{
		"status":      "error",
		"description": err.Error(),
	})
}

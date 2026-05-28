package handler

import (
	"invent-web-app/internal/app/ds"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) GetPage(ctx *gin.Context) {
	laborants, err := h.Repository.GetAbleLaborants()
	if err != nil {
		logrus.Error("Ошибка получения списка лаборантов:", err)
		laborants = []string{}
	}

	ctx.HTML(http.StatusOK, "create-ticket.html", gin.H{
		"time":      time.Now().Format("15:04:05"),
		"laborants": laborants,
	})
}

func (h *Handler) CreateTicket(ctx *gin.Context) {

	title := ctx.PostForm("title")
	description := ctx.PostForm("description")
	laborant := ctx.PostForm("laborant")
	author := ctx.PostForm("author")

	if author == "" {
		author = "Гость_TMP" // TMP!!!
	}

	if title == "" || description == "" {
		laborants, _ := h.Repository.GetAbleLaborants()

		ctx.HTML(http.StatusBadRequest, "create-ticket.html", gin.H{
			"error":     "Заголовок и описание обязательны",
			"time":      time.Now().Format("15:04:05"),
			"laborants": laborants,
			"old_title": title,
			"old_desc":  description,
		})
		return
	}

	ticket := ds.Ticket{
		Title:       title,
		Description: description,
		Laborant:    laborant,
		Author:      author,
		Status:      "Черновик",
	}

	if err := h.Repository.CreateTicket(&ticket); err != nil {
		logrus.Error("Критическая ошибка при создании заявки:", err)
		ctx.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Не удалось сохранить заявку. Попробуйте позже.",
		})
		return
	}
	ctx.Redirect(http.StatusFound, "/index")
}

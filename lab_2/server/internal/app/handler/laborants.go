package handler

import (
	"invent-web-app/internal/app/ds"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Лаборанты

func (h *Handler) GetLaborants(ctx *gin.Context) {
	tickets, err := h.Repository.GetTickets()
	if err != nil {
		logrus.Error(err)
		tickets = []ds.Ticket{}
	}

	ctx.HTML(http.StatusOK, "laborants.html", gin.H{
		"time":    time.Now().Format("15:04:05"),
		"tickets": tickets,
	})
}

//Временное решение для POST-удаления:

func (h *Handler) CancelLastDraft(ctx *gin.Context) {
	author := "Пользователь"

	sql := `UPDATE tickets 
            SET status = 'Удалена', updated_at = ? 
            WHERE id = (
                SELECT id FROM (
                    SELECT id FROM tickets 
                    WHERE author = ? AND status = 'Черновик' 
                    ORDER BY created_at DESC 
                    LIMIT 1
                ) as t
            )`

	// Вызываем универсальный метод!
	rows, err := h.Repository.ExecSQL(sql, time.Now(), author)

	if err != nil {
		logrus.Error("SQL Error:", err)
	} else if rows == 0 {
		logrus.Warn("Черновиков не найдено")
	}

	ctx.Redirect(http.StatusFound, "/laborants")
}

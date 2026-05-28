package handler

import (
	"invent-web-app/internal/app/ds"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Последняя активность
func (h *Handler) GetLastActivitys(ctx *gin.Context) {
	activities, err := h.Repository.GetLastActivities()
	if err != nil {
		logrus.Error(err)
		activities = []ds.Activity{}
	}

	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"time":       time.Now().Format("15:04:05"),
		"activities": activities,
	})
}

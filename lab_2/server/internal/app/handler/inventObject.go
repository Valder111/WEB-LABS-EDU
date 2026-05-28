package handler

import (
	"invent-web-app/internal/app/ds"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Инвентарь

func (h *Handler) GetInventorys(ctx *gin.Context) {
	var inventorys []ds.InventObject
	var err error

	searchQuery := ctx.Query("query")
	if searchQuery == "" {
		inventorys, err = h.Repository.GetInventorys()
	} else {
		inventorys, err = h.Repository.GetInventorysByTitle(searchQuery)
	}
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	ctx.HTML(http.StatusOK, "inventory.html", gin.H{
		"time":       time.Now().Format("15:04:05"),
		"inventorys": inventorys,
		"query":      searchQuery,
	})
}

func (h *Handler) GetInventory(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "неверный ID"})
		return
	}

	inventory, err := h.Repository.GetInventory(id)
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusNotFound, "error.html", gin.H{"error": err.Error()})
		return
	}

	ctx.HTML(http.StatusOK, "inventory-detail.html", gin.H{
		"inventory": inventory,
	})
}

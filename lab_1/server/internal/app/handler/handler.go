package handler

import (
	"net/http"
	"strconv"
	"time"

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

// Последняя активность

func (h *Handler) GetLastActivitys(ctx *gin.Context) {
	activities, err := h.Repository.GetLastActivities()
	if err != nil {
		logrus.Error(err)
		activities = []repository.Activity{}
	}

	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"time":       time.Now().Format("15:04:05"),
		"activities": activities,
	})
}

// Инвентарь

func (h *Handler) GetInventorys(ctx *gin.Context) {
	var inventorys []repository.InventObject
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

// Лаборанты

func (h *Handler) GetLaborants(ctx *gin.Context) {
	tickets, err := h.Repository.GetTickets()
	if err != nil {
		logrus.Error(err)
		tickets = []repository.Ticket{}
	}

	ctx.HTML(http.StatusOK, "laborants.html", gin.H{
		"time":    time.Now().Format("15:04:05"),
		"tickets": tickets,
	})
}

func (h *Handler) CreateTicket(ctx *gin.Context) {
	ticket := repository.Ticket{
		Title:       ctx.PostForm("title"),
		Description: ctx.PostForm("description"),
		Laborant:    ctx.PostForm("laborant"),
		Author:      "Текущий пользователь",
		CreatedAt:   time.Now().Format("02.01.2006 15:04"),
		Status:      "Новый",
	}

	err := h.Repository.CreateTicket(ticket)
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	ctx.Redirect(http.StatusFound, "/laborants")
}

// Старый код

/*
func (h *Handler) GetOrders(ctx *gin.Context) {
	orders, err := h.Repository.GetOrders()
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	ctx.HTML(http.StatusOK, "orders.html", gin.H{
		"time":   time.Now().Format("15:04:05"),
		"orders": orders,
	})
}

func (h *Handler) GetOrder(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "неверный ID"})
		return
	}

	order, err := h.Repository.GetOrder(id)
	if err != nil {
		logrus.Error(err)
		ctx.HTML(http.StatusNotFound, "error.html", gin.H{"error": err.Error()})
		return
	}

	ctx.HTML(http.StatusOK, "order.html", gin.H{
		"order": order,
	})
}
*/

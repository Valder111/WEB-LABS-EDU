package api

import (
	"invent-web-app/internal/app/handler"
	"invent-web-app/internal/app/repository"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func StartServer() {
	log.Println("Starting server")

	repo, err := repository.NewRepository()
	if err != nil {
		logrus.Error("Ошибка инициализации репозитория")
	}

	handler := handler.NewHandler(repo)

	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./resources")

	r.GET("/index", handler.GetLastActivitys)
	r.GET("/inventory", handler.GetInventorys)
	r.GET("/inventory/:id", handler.GetInventory)
	r.GET("/laborants", handler.GetLaborants)

	//r.POST("/create-ticket", handler.CreateTicket) // Будущая отправка формы

	r.Run()
	log.Println("Server down")
}

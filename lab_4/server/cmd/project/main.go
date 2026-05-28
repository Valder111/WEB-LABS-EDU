package main

// @title Inventory Web App API
// @version 1.0
// @description REST API для учёта оборудования и приёма заявок на обслуживании на кафедре ИСиТ ЗГУ
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact url http://www.swagger.io/support
// @host localhost:8000
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT access token. Формат: `Bearer <token>`
// @securityDefinitions.apikey CookieAuth
// @in cookie
// @name access_token

import (
	"invent-web-app/internal/api"
	"invent-web-app/internal/app/config"
	"invent-web-app/internal/app/dsn"
	"invent-web-app/internal/app/handler"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	_ "invent-web-app/docs" // ← импорт для генерации Swagger документации

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// Config + DB
	conf, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("config: %v", err)
	}
	// Reposinit
	rep, err := repository.New(dsn.FromEnv())
	if err != nil {
		logrus.Fatalf("repository: %v", err)
	}

	// Handlers
	apiHandler := api.NewAPI(rep)          // REST API
	pageHandler := handler.NewHandler(rep) // HTML-страницы

	// Router
	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler( // Swagger UI
		swaggerFiles.Handler,
		ginSwagger.URL("/swagger/doc.json")))

	// API + HTML + Static
	apiHandler.Register(router) // /api/v1/* (JSON)

	// pkg_strat
	application := pkg.NewApp(conf, router, pageHandler)
	application.RunApp()
}

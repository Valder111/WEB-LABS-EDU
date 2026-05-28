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
	"invent-web-app/internal/pkg/logging"
	"invent-web-app/internal/pkg/metrics"
	"invent-web-app/internal/pkg/storage"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"

	_ "invent-web-app/docs" // ← импорт для генерации Swagger документации

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// Logging (logrus)
	logging.Init()

	// Gin mode (debug/release) from env
	if v := strings.TrimSpace(os.Getenv("GIN_MODE")); v != "" {
		gin.SetMode(v)
	} else {
		switch strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) {
		case "dev", "development", "local":
			gin.SetMode(gin.DebugMode)
		default:
			gin.SetMode(gin.ReleaseMode)
		}
	}

	// Config + DB
	conf, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("config: %v", err)
	}

	// Storage (Minio)
	minioClient, err := storage.NewMinioStorage(storage.MinioConfig{
		Endpoint:       conf.Minio.Endpoint,
		AccessKey:      conf.Minio.AccessKey,
		SecretKey:      conf.Minio.SecretKey,
		Bucket:         conf.Minio.Bucket,
		UseSSL:         conf.Minio.UseSSL,
		PublicEndpoint: conf.Minio.PublicEndpoint,
	})
	if err != nil {
		logrus.Fatalf("minio: %v", err)
	}

	// Repository (DB + storage)
	rep, err := repository.New(dsn.FromEnv(), minioClient)
	if err != nil {
		logrus.Fatalf("repository: %v", err)
	}

	uploadLimits := storage.UploadLimitsFromEnv()

	// Handlers
	apiHandler := api.NewAPI(rep, conf.FrontendPublicURL, uploadLimits) // REST API
	pageHandler := handler.NewHandler(rep)                              // HTML-страницы

	// Router
	router := gin.New()                                   // новый движок Gin
	router.Use(gin.Recovery())                            // восстановление после падений
	router.Use(metrics.GinMetrics())                      // метрики запросов
	router.Use(logging.GinLogger())                       // логирование запросов
	router.GET("/metrics", gin.WrapH(promhttp.Handler())) // метрики Prometheus
	router.GET("/swagger/*any", ginSwagger.WrapHandler(   // Swagger UI
		swaggerFiles.Handler,
		ginSwagger.URL("/swagger/doc.json")))

	// API + HTML + Static
	apiHandler.Register(router) // /api/... (JSON)

	// pkg_strat
	application := pkg.NewApp(conf, router, pageHandler)
	application.RunApp()
}

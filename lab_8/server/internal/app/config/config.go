package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Config struct {
	ServiceHost       string
	ServicePort       int
	Minio             MinioConfig
	FrontendPublicURL string // из env FRONTEND_PUBLIC_URL: база клиента для QR (без завершающего /)
}

type MinioConfig struct {
	Endpoint       string
	AccessKey      string
	SecretKey      string
	Bucket         string
	UseSSL         bool
	PublicEndpoint string
}

func NewConfig() (*Config, error) {
	var err error

	configName := "config"
	// Загружаем .env из распространённых мест запуска:
	// - при запуске из /server: ".env"
	// - при запуске из корня репозитория: "server/.env"
	_ = godotenv.Load(".env")
	_ = godotenv.Load("server/.env")
	if os.Getenv("CONFIG_NAME") != "" {
		configName = os.Getenv("CONFIG_NAME")
	}

	viper.SetConfigName(configName)
	viper.SetConfigType("toml")
	viper.AddConfigPath("config")
	viper.AddConfigPath(".")
	viper.WatchConfig()

	err = viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	cfg := &Config{}           // создаем объект конфига
	err = viper.Unmarshal(cfg) // читаем информацию из файла,
	// конвертируем и затем кладем в нашу переменную cfg
	if err != nil {
		return nil, err
	}

	log.Info("config parsed")

	// MinIO config
	cfg.Minio = MinioConfig{
		Endpoint:       os.Getenv("MINIO_ENDPOINT"),
		AccessKey:      os.Getenv("MINIO_ACCESS_KEY"),
		SecretKey:      os.Getenv("MINIO_SECRET_KEY"),
		Bucket:         os.Getenv("MINIO_BUCKET"),
		PublicEndpoint: os.Getenv("MINIO_PUBLIC_ENDPOINT"),
	}
	// optional bool
	if os.Getenv("MINIO_USE_SSL") == "true" || os.Getenv("MINIO_USE_SSL") == "1" {
		cfg.Minio.UseSSL = true
	}

	if v := strings.TrimSpace(os.Getenv("FRONTEND_PUBLIC_URL")); v != "" {
		cfg.FrontendPublicURL = strings.TrimRight(v, "/")
	}

	return cfg, nil
}

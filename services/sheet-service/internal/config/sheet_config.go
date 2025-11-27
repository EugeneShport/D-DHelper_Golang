package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort    string
	DatabaseURL string
}

func Load() *Config {
	// Если файл .env существует, загружаем его (для локальной разработки)
	_ = godotenv.Load("./config/.env")
	_ = godotenv.Load("./config/postgres.env")

	cfg := &Config{
		HTTPPort:    os.Getenv("HTTP_PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8082"
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	return cfg
}

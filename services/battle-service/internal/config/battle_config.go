package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort      string
	DatabaseURL   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	GatewayURL    string
}

func Load() *Config {
	// Если файл .env существует, загружаем его (для локальной разработки)
	_ = godotenv.Load("./config/.env")
	_ = godotenv.Load("./config/postgres.env")
	_ = godotenv.Load("./config/redis.env")

	cfg := &Config{
		HTTPPort:      os.Getenv("HTTP_PORT"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		GatewayURL:    os.Getenv("GATEWAY_URL"),
	}

	if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
		db, err := strconv.Atoi(dbStr)
		if err != nil {
			log.Fatalf("invalid REDIS_DB value: %v", err)
		}
		cfg.RedisDB = db
	} else {
		cfg.RedisDB = 0
	}

	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8081"
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if cfg.RedisAddr == "" {
		log.Fatal("REDIS_ADDR is required")
	}
	if cfg.GatewayURL == "" {
		log.Fatal("GATEWAY_URL is required")
	}

	return cfg
}

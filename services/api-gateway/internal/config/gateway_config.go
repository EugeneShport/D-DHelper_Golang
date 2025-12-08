package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort         string `env:"HTTP_PORT" envDefault:"8080"`
	DatabaseURL      string `env:"DATABASE_URL" envRequired:"true"`
	SheetServiceURL  string `env:"SHEET_SERVICE_URL" envDefault:"http://sheet-service:8082"`
	BattleServiceURL string `env:"BATTLE_SERVICE_URL" envDefault:"http://battle-service:8081"`
}

func Load() *Config {
	// Если файл .env существует, загружаем его (для локальной разработки)
	_ = godotenv.Load("./config/.env")
	_ = godotenv.Load("./config/postgres.env")

	cfg := &Config{
		HTTPPort:         os.Getenv("HTTP_PORT"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		SheetServiceURL:  os.Getenv("SHEET_SERVICE_URL"),
		BattleServiceURL: os.Getenv("BATTLE_SERVICE_URL"),
	}

	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8080"
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	if cfg.SheetServiceURL == "" {
		log.Fatal("SHEET_SERVICE_URL is required")
	}

	if cfg.BattleServiceURL == "" {
		log.Fatal("BATTLE_SERVICE_URL is required")
	}
	log.Printf("Config loaded: HTTP_PORT=%s, DB=ok, Sheet=%s, Battle=%s",
		cfg.HTTPPort, cfg.SheetServiceURL, cfg.BattleServiceURL)

	return cfg
}

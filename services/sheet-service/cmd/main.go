// @title Sheet Service API
// @version 1.0
// @description Сервис для работы с монстрами (Sheet Service)
// @host localhost:8082
// @BasePath /
// @schemes http

// @securityDefinitions.apikey SessionAuth
// @in cookie
// @name session_id

package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"sheet-service/internal/config"
	"sheet-service/internal/handler"
	"sheet-service/internal/service"
	"sheet-service/internal/storage"
	migration "sheet-service/migrations"

	_ "sheet-service/docs"
)

func main() {

	cfg := config.Load()

	db, err := storage.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close db: %v", err)
		}
	}()

	migration.RunMigrations(db, "/app/migrations")

	monsterStorage := storage.NewMonsterStorage(db)
	sheetService := service.NewSheetService(monsterStorage)

	h := handler.NewHandler(sheetService)

	r := gin.New()
	handler.SetupRoutes(r, h)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Sheet service running on :%s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	log.Println("Server exited cleanly")
}

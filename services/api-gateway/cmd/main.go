// @title API Gateway
// @version 1.0
// @description API Gateway

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey SessionAuth
// @in cookie
// @name session_id

package main

import (
	_ "api-gateway/docs"
	"api-gateway/internal/config"
	"api-gateway/internal/handler"
	"api-gateway/internal/service"
	"api-gateway/internal/storage"
	migration "api-gateway/migrations"

	"github.com/gin-gonic/gin"

	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {

	// Загрузка config
	cfg := config.Load()

	// Подключение к БД
	dbService, err := service.NewDBService(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	defer func(dbService *service.DBService) {
		err := dbService.Close()
		if err != nil {

		}
	}(dbService)

	migration.RunMigrations(dbService.DB, "/app/migrations")

	// Сервисы
	userStorage := storage.NewUserStorage(dbService.DB)
	userService := service.NewUserService(userStorage)
	sessionStorage := storage.NewSessionStorage(dbService.DB)
	authService := service.NewAuthService(sessionStorage)

	// Хендлеры
	h := handler.NewHandlers(userService, authService)

	r := gin.New()

	handler.SetupRoutes(r, h, cfg, authService)

	r.NoRoute(func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/pages/404.html")
	})

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("API Gateway running on port %s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down API Gateway...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	log.Println("API Gateway exited cleanly")
}

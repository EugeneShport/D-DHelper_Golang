package main

import (
	"api-gateway/internal/client"
	"api-gateway/internal/config"
	"api-gateway/internal/handler"
	"api-gateway/internal/middleware"
	"api-gateway/internal/service"
	"api-gateway/internal/storage"
	migration "api-gateway/migrations"

	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	log.Println("PostgreSQL connected")

	// Services
	sheetClient := client.NewSheetClient("http://sheet-service:8082")
	monstersService := service.NewMonstersService(sheetClient)

	userStorage := storage.NewUserStorage(dbService.DB)
	userService := service.NewUserService(userStorage)
	sessionStorage := storage.NewSessionStorage(dbService.DB)
	authService := service.NewAuthService(sessionStorage)

	// Handlers
	rootHandler := handler.NewHandler()
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(userService, authService)
	monstersHandler := handler.NewMonstersHandler(monstersService)

	mux := http.NewServeMux()

	// Публичные эндпоинты
	mux.HandleFunc("/health", rootHandler.Health)
	mux.HandleFunc("/status", rootHandler.Status) // Статус всех сервисов для фронтенда
	mux.Handle("/metrics", promhttp.Handler())    // метрики prometheus

	mux.HandleFunc("/v1/register", authHandler.Register)
	mux.HandleFunc("/v1/login", authHandler.Login)

	// Защищенные эндпоинты
	mux.Handle("/v1/users", middleware.AuthMiddleware(authService)(http.HandlerFunc(userHandler.ServeUsers)))
	mux.Handle("/v1/logout", middleware.AuthMiddleware(authService)(http.HandlerFunc(authHandler.Logout)))
	mux.Handle("/v1/auth/validate", middleware.AuthMiddleware(authService)(http.HandlerFunc(authHandler.ValidateSession)))

	mux.Handle("/v1/monsters", middleware.AuthMiddleware(authService)(http.HandlerFunc(monstersHandler.Handle)))
	mux.Handle("/v1/monsters/", middleware.AuthMiddleware(authService)(http.HandlerFunc(monstersHandler.Handle)))

	handlerChain := middleware.CORS(
		middleware.Logging(
			middleware.Recovery(mux),
		),
	)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      handlerChain,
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

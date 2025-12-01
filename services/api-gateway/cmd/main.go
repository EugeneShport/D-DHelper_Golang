package main

import (
	"api-gateway/internal/client"
	"api-gateway/internal/config"
	"api-gateway/internal/handler"
	"api-gateway/internal/middleware"
	"api-gateway/internal/service"
	"api-gateway/internal/storage"
	"database/sql"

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

	cfg := config.Load()

	db, err := storage.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	log.Println("PostgreSQL connected")

	gatewayService := service.NewGatewayService(db)

	sheetClient := client.NewSheetClient("http://sheet-service:8082")

	monstersService := service.NewMonstersService(sheetClient)

	rootHandler := handler.NewHandler()
	monstersHandler := handler.NewMonstersHandler(monstersService)

	userStorage := storage.NewUserStorage(db)
	userService := service.NewUserService(userStorage)
	userHandler := handler.NewUserHandler(userService)

	mux := http.NewServeMux()

	// health
	mux.HandleFunc("/health", rootHandler.Health)

	// Статус всех сервисов для фронтенда
	mux.HandleFunc("/status", rootHandler.Status)

	// метрики prometheus
	mux.Handle("/metrics", promhttp.Handler())

	// регистрация нового пользователя
	mux.HandleFunc("/v1/registration", userHandler.Registration)

	// запросы в sheet-service
	mux.HandleFunc("/v1/monsters", monstersHandler.Handle)
	mux.HandleFunc("/v1/monsters/", monstersHandler.Handle)

	_ = gatewayService // пока не используется

	handlerChain :=
		middleware.CORS(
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

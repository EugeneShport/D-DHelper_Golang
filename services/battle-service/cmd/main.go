package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"battle-service/internal/config"
	"battle-service/internal/handler"
	"battle-service/internal/service"
	"battle-service/internal/storage"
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

	rdb, err := storage.ConnectRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			log.Printf("failed to close redis: %v", err)
		}
	}()

	svc := service.NewBattleService(db, rdb)
	h := handler.NewHandler(db, rdb)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	_ = svc // заглушка

	go func() {
		log.Printf("HTTP server running on port %s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// GS
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	if err := db.Close(); err != nil {
		log.Printf("failed to close postgres: %v", err)
	}
	if err := rdb.Close(); err != nil {
		log.Printf("failed to close redis: %v", err)
	}

	log.Println("Server exited cleanly")

}

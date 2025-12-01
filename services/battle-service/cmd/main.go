package main

import (
	"battle-service/internal/middleware"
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
	migration "battle-service/migrations"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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

	migration.RunMigrations(db, "/app/migrations")

	svc := service.NewBattleService(db, rdb)
	h := handler.NewHandler(db, rdb)

	// метрика: стандартные метрики Go и процесса
	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector())
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	reg.MustRegister(middleware.HTTPRequests, middleware.HTTPDuration)

	// метрика: количество созданных боев
	battleCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "battleservice_battles_created_total",
			Help: "Total number of battles created",
		},
	)
	reg.MustRegister(battleCounter)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)

	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	mux.HandleFunc("/v1/battles", middleware.WithMetrics("/v1/battles", h.BattlesHandler))
	mux.HandleFunc("/v1/battles/", middleware.WithMetrics("/v1/battles/:id", h.BattleByIDHandler))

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

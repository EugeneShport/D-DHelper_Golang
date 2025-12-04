package main

import (
	"battle-service/internal/clients"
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

	gwClient, err := clients.NewAPIGatewayClient("http://api-gateway:8080")
	if err != nil {
		log.Fatalf("Gateway client init failed: %v", err)
	}

	repo := storage.NewPostgresRepository(db)
	cache := storage.NewRedisCache(rdb)

	bs := service.NewBattleService(repo, cache, gwClient)
	h := handler.NewHandler(db, rdb)

	battlesHandler := handler.NewBattleHandler(bs, gwClient)
	monstersHandler := handler.NewMonsterHandler(bs, gwClient)
	//sceneHandler := handler.NewSceneHandler(bs, gwClient)

	_, _ := battlesHandler, monstersHandler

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

	// HTTP
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)

	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	/*
		// роуты битвы
		mux.HandleFunc("/v1/battles", middleware.WithMetrics("/v1/battles", battlesHandler.))
		mux.HandleFunc("/v1/scenes", middleware.WithMetrics("/v1/scenes, h.GetScenes).Methods("GET") // GET
		mux.HandleFunc("/v1/scenes", middleware.WithMetrics("/v1/scenes", h.CreateScene).Methods("POST") // POST
		mux.HandleFunc("/v1/scenes/{id}", middleware.WithMetrics("/v1/scenes/{id}", h.GetScene).Methods("GET")  // GET
		mux.HandleFunc("/v1/scenes/{id}", middleware.WithMetrics("/v1/scenes/{id}", h.UpdateScene).Methods("PATCH") // PATCH
		mux.HandleFunc("/v1/scenes/{id}", middleware.WithMetrics("/v1/scenes/{id}", h.DeleteScene).Methods("DELETE")  // DELETE
		mux.HandleFunc("/v1/scenes/{id}/participants", middleware.WithMetrics("/v1/scenes/{id}/participants", h.GetParticipants).Methods("GET") // GET


		mux.HandleFunc("/v1/scenes/{id}/start", middleware.WithMetrics("/v1/scenes/{id}/start", h.StartBattle).Methods("POST")
		mux.HandleFunc("/v1/scenes/{id}/battle", middleware.WithMetrics("/v1/scenes/{id}/battle", h.GetBattle).Methods("GET")
		mux.HandleFunc("/v1/scenes/{id}/next-turn", middleware.WithMetrics("/v1/scenes/{id}/next-turn", h.NextTurn).Methods("POST")
		mux.HandleFunc("/v1/scenes/{id}/pause", middleware.WithMetrics("/v1/scenes/{id}/pause", h.PauseBattle).Methods("POST")
		mux.HandleFunc("/v1/scenes/{id}/complete", middleware.WithMetrics("/v1/scenes/{id}/complete", h.EndBattle).Methods("POST")
		mux.HandleFunc("/v1/participants/{id}/hp", middleware.WithMetrics("/v1/participants/{id}/hp", h.UpdateParticipantHP).Methods("PATCH")

		// роуты монстров
		// проверить что приходит, может передавать только Имя и id
		mux.HandleFunc("/v1/monsters", middleware.WithMetrics("/v1/monsters", monstersHandler.GetMonsters))
		// дописать метод MonsterByID, хз нужно это или нет
		mux.HandleFunc("/v1/monsters/", middleware.WithMetrics("/v1/monsters/", monstersHandler.SearchMonsters))
		mux.HandleFunc("/v1/monsters/search", middleware.WithMetrics("/v1/monsters/search" ,monstersHandler.SearchMonsters))
	*/
	// роуты сцен

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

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

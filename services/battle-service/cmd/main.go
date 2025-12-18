// @title Battle Service API
// @version 1.0
// @description API сервиса боёв и сцен
// @BasePath /v1
// @securityDefinitions.apikey SessionAuth
// @in header
// @name X-User-Id

package main

import (
	"battle-service/internal/clients"
	"battle-service/internal/middleware"
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"battle-service/internal/config"
	"battle-service/internal/handler"
	"battle-service/internal/service"
	"battle-service/internal/storage"
	migration "battle-service/migrations"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	_ "battle-service/docs"
)

type InstanceService struct {
	instanceRepo storage.InstanceRepoInterface
	combatRepo   storage.CombatRepoInterface
	sceneRepo    storage.SceneRepoInterface
	cache        storage.Cache
}

type BattleService struct {
	combatRepo storage.CombatRepoInterface
	cache      storage.Cache
	gateway    clients.GatewayClient
}

type SceneService struct {
	repo storage.SceneRepoInterface
}

func initDependencies(cfg *config.Config) (db *sql.DB, rdb *redis.Client, gwClient clients.GatewayClient) {
	var err error

	// Postgres
	db, err = storage.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}

	// Redis
	rdb, err = storage.ConnectRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	// API Gateway клиент
	gwClient, err = clients.NewAPIGatewayClient(cfg.GatewayURL)
	if err != nil {
		log.Fatalf("Gateway client init failed: %v", err)
	}

	return db, rdb, gwClient
}

func main() {

	cfg := config.Load()

	db, rdb, gwClient := initDependencies(cfg)
	defer db.Close()
	defer rdb.Close()

	migration.RunMigrations(db, "/app/migrations")
	sceneRepo := storage.NewPostgresRepository(db)
	instanceRepo := storage.NewPostgresSceneInstanceRepository(db)
	combatRepo := storage.NewPostgresCombatResultsRepository(db)
	cache := storage.NewRedisCache(rdb)

	battleService := service.NewBattleService(instanceRepo, combatRepo, cache, gwClient)
	instanceService := service.NewInstanceService(instanceRepo, combatRepo, sceneRepo, cache, battleService)
	sceneService := service.NewSceneService(sceneRepo, gwClient)

	sceneHandler := handler.NewSceneTemplateHandler(sceneService)

	// Хендлеры
	handlers := &handler.Handlers{
		SceneTemplate: sceneHandler,
		SceneInstance: handler.NewSceneInstanceHandler(instanceService),
		Battle:        handler.NewBattleHandler(battleService, instanceService),
		Monster:       handler.NewMonsterHandler(battleService, gwClient),
		Health:        handler.NewHealthHandler(db, rdb),
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.GinLogger())
	r.Use(middleware.GinPrometheus())
	r.Use(middleware.SetUserContext())

	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false

	// метрика: стандартные метрики Go и процесса
	// Prometheus метрики
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		middleware.HTTPRequests,
		middleware.HTTPDuration,
	)
	r.GET("/metrics", gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{})))

	// Health
	r.GET("/health", handlers.Health.Health)

	// API
	api := r.Group("/v1")
	{
		api.GET("/swagger/battle-service/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

		// Авторизация на всё API
		auth := api.Group("")
		auth.Use(middleware.GinAuth())

		// роуты
		handler.SetupRoutes(auth, handlers)
	}

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("HTTP server running on port %s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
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

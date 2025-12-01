package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"sheet-service/internal/config"
	"sheet-service/internal/handler"
	"sheet-service/internal/middleware"
	"sheet-service/internal/service"
	"sheet-service/internal/storage"
	migration "sheet-service/migrations"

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

	migration.RunMigrations(db, "/app/migrations")

	monsterStorage := storage.NewMonsterStorage(db)
	svc := service.NewSheetService(monsterStorage)

	h := handler.NewHandler(svc)

	reg := prometheus.NewRegistry()

	// Стандартные метрики Go и процесса
	reg.MustRegister(collectors.NewGoCollector())
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	// Счётчик созданных мобов
	monsterCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "sheetservice_monsters_created_total",
			Help: "Total number of monsters created",
		},
	)
	reg.MustRegister(monsterCounter)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)

	// метрики prometheus
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	mux.HandleFunc("/v1/monsters", middleware.WithMetrics("/v1/monsters", h.MonstersHandler))
	mux.HandleFunc("/v1/monsters/", middleware.WithMetrics("/v1/monsters/:id", h.MonsterByIDHandler))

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

/*
// Инициализация тестовыми данными
func initTestData() {
	testMonsters := []Monster{
		{
			ID:          uuid.New().String(),
			Name:        "Древний красный дракон",
			MaxHP:       546,
			AC:          22,
			Str:         30,
			Dex:         10,
			Con:         29,
			Int:         18,
			Wis:         15,
			Cha:         23,
			Description: "Могущественный дракон, извергающий пламя. Имеет сопротивление к магии.",
			CreatedBy:   "Мастер",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          uuid.New().String(),
			Name:        "Лич",
			MaxHP:       135,
			AC:          17,
			Str:         11,
			Dex:         16,
			Con:         16,
			Int:         20,
			Wis:         14,
			Cha:         16,
			Description: "Бессмертный некромант, повелевающий армией мертвых.",
			CreatedBy:   "Мастер",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          uuid.New().String(),
			Name:        "Гоблин",
			MaxHP:       7,
			AC:          15,
			Str:         8,
			Dex:         14,
			Con:         10,
			Int:         10,
			Wis:         8,
			Cha:         8,
			Description: "Маленькое злобное существо, охотящееся стаями.",
			CreatedBy:   "Мастер",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	store.Lock()
	for i := range testMonsters {
		store.monsters[testMonsters[i].ID] = &testMonsters[i]
	}
	store.Unlock()

	fmt.Printf("Добавлено %d тестовых монстров\n", len(testMonsters))
}
*/

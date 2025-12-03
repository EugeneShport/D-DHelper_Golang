package handler

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"github.com/redis/go-redis/v9"
)

type Handler struct {
	DB  *sql.DB
	RDB *redis.Client
}

func NewHandler(db *sql.DB, rdb *redis.Client) *Handler {
	return &Handler{
		DB:  db,
		RDB: rdb,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	// переделать , структурная ошибка , перенести обращение в storage!!!
	if err := h.DB.Ping(); err != nil {
		log.Printf("Postgres unhealthy: %v", err)
		http.Error(w, "Postgres unhealthy", http.StatusInternalServerError)
		return
	}

	if err := h.RDB.Ping(context.Background()).Err(); err != nil {
		log.Printf("Redis unhealthy: %v", err)
		http.Error(w, "Redis unhealthy", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"status":"ok"}`))
	if err != nil {
		log.Printf("failed to write response for %s %s: %v", r.Method, r.URL.Path, err)
	}
}

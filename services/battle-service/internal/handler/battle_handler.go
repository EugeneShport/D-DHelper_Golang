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

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

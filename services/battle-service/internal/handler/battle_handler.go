package handler

import (
	"context"
	"database/sql"
	"encoding/json"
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

func (h *Handler) BattlesHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		// Возвращаем пустой массив
		json.NewEncoder(w).Encode([]any{})
	case http.MethodPost:
		// Возвращаем  заглушку!!
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "battle-1"})
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Заглушка: конкретный бой по ID
func (h *Handler) BattleByIDHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		// Возвращаем  заглушку!!
		json.NewEncoder(w).Encode(map[string]string{"id": "battle-1"})
	case http.MethodPatch:
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"id": "battle-1"})
	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

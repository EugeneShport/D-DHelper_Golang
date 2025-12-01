//go:generate mockgen -destination=mocks/mock_service.go -package=mocks sheet-service/internal/service SheetService)
package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sheet-service/internal/dto"
	"sheet-service/internal/service"
	"strings"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	Service service.SheetServiceInterface
}

func NewHandler(s service.SheetServiceInterface) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Debug-Handler", "SheetService")

	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"status":"ok"}`))
	if err != nil {
		log.Printf("failed to write response for %s %s: %v", r.Method, r.URL.Path, err)
	}
}

func (h *Handler) MetricsHandler() http.Handler {
	return promhttp.Handler()
}

func (h *Handler) MonstersHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	switch r.Method {
	case http.MethodGet:
		h.getAllMonsters(w, r)
	case http.MethodPost:
		h.createMonster(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) MonsterByIDHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	// Извлекаем id
	id := strings.TrimPrefix(r.URL.Path, "/v1/monsters/")
	id = strings.TrimPrefix(id, "/monsters/")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getMonster(w, r, id)
	case http.MethodPatch:
		h.updateMonster(w, r, id)
	case http.MethodDelete:
		h.deleteMonster(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Получить всех монстров
func (h *Handler) getAllMonsters(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	monsters, err := h.Service.GetAllMonsters(context.Background())
	if err != nil {
		http.Error(w, "Failed to fetch monsters", http.StatusInternalServerError)
		return
	}
	writeJSON(w, monsters)
}

// Получить одного монстра по ID
func (h *Handler) getMonster(w http.ResponseWriter, r *http.Request, id string) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	m, err := h.Service.GetMonster(context.Background(), id)
	if err != nil {
		http.Error(w, "Monster not found", http.StatusNotFound)
		return
	}
	writeJSON(w, m)
}

// Создать нового монстра
func (h *Handler) createMonster(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	var m dto.MonsterCreateDTO
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	monster, err := h.Service.CreateMonster(context.Background(), m)
	if err != nil {
		http.Error(w, "Failed to create monster", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	writeJSON(w, monster)
}

// Обновить монстра
func (h *Handler) updateMonster(w http.ResponseWriter, r *http.Request, id string) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	var m dto.MonsterUpdateDTO
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	update := m.ToMap()
	monster, err := h.Service.UpdateMonster(context.Background(), id, update)
	if err != nil {
		http.Error(w, "Failed to update monster", http.StatusInternalServerError)
		return
	}

	writeJSON(w, monster)
}

// Удалить монстра
func (h *Handler) deleteMonster(w http.ResponseWriter, r *http.Request, id string) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "SheetService")

	err := h.Service.DeleteMonster(context.Background(), id)
	if err != nil {
		http.Error(w, "Failed to delete monster", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

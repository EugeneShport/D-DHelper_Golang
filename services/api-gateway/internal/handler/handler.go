package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type RootHandler struct{}

func NewHandler() *RootHandler {
	return &RootHandler{}
}

func (h *RootHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	resp := map[string]string{
		"status": "ok",
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to write health response: %v", err)
	}
}

func (h *RootHandler) Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := map[string]string{
		"api_gateway": "ok",
		"sheet":       checkServiceHealth("http://sheet-service:8082/health", 2*time.Second),
		"battle":      checkServiceHealth("http://battle-service:8081/health", 2*time.Second),
	}

	for _, s := range status {
		if s != "ok" {
			w.WriteHeader(http.StatusServiceUnavailable)
			break
		}
	}

	if err := json.NewEncoder(w).Encode(status); err != nil {
		log.Printf("failed to encode health response: %v", err)
	}
}

func checkServiceHealth(url string, timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "error"
	}

	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "error"
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return "ok"
	}
	return "error"
}

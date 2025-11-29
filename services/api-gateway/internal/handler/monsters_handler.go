package handler

import (
	"api-gateway/internal/service"
	"io"
	"log"
	"net/http"
)

type MonstersHandler struct {
	Service *service.MonstersService
}

func NewMonstersHandler(s *service.MonstersService) *MonstersHandler {
	return &MonstersHandler{Service: s}
}

func (h *MonstersHandler) Handle(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handling %s %s", r.Method, r.URL.Path)
	w.Header().Set("X-Debug-Handler", "APIGateway")

	path := r.URL.Path

	resp, err := h.Service.Proxy(r, path)
	if err != nil {
		log.Printf("Proxy error: %v", err)
		http.Error(w, "service unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

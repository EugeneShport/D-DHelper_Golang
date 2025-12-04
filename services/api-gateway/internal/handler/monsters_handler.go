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
	//w.Header().Set("X-Debug-Handler", "APIGateway")

	path := r.URL.Path

	resp, err := h.Service.Proxy(r, path)
	if err != nil {
		log.Printf("Proxy error: %v", err)
		writeError(w, http.StatusBadGateway, "service unavailable")
		return
	}
	defer resp.Body.Close()

	for k, values := range resp.Header {
		for _, v := range values {
			w.Header().Set(k, v)
		}
	}

	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("Failed to copy response body to client: %v", err)
	}
}

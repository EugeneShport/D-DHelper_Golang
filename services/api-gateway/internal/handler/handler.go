package handler

import (
	"log"
	"net/http"
)

type RootHandler struct{}

func NewHandler() *RootHandler {
	return &RootHandler{}
}

func (h *RootHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("OK"))
	if err != nil {
		log.Printf("failed to write response for %s %s: %v", r.Method, r.URL.Path, err)
	}
}

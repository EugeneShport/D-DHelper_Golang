package service

import (
	"io"
	"net/http"

	"api-gateway/internal/client"
	"log"
)

type MonstersService struct {
	Sheet *client.SheetClient
}

func NewMonstersService(sheet *client.SheetClient) *MonstersService {
	return &MonstersService{Sheet: sheet}
}

func (s *MonstersService) Proxy(r *http.Request, path string) (*http.Response, error) {
	log.Printf("Proxying request to Sheet Service: %s %s", r.Method, path)

	var body io.Reader
	if r.Body != nil {
		body = r.Body
	}

	resp, err := s.Sheet.ForwardRequest(r.Method, path, body)
	if err != nil {
		log.Printf("SheetClient error: %v", err)
		return nil, err
	}

	log.Printf("SheetClient response: %s", resp.Status)
	return resp, nil
}

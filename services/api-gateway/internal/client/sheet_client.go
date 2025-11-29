package client

import (
	"io"
	"log"
	"net/http"
)

type SheetClient struct {
	BaseURL string
	Client  *http.Client
}

func NewSheetClient(baseURL string) *SheetClient {
	return &SheetClient{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

func (c *SheetClient) ForwardRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.BaseURL + path
	log.Printf("Forwarding to Sheet Service: %s %s", method, url)

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	return c.Client.Do(req)
}

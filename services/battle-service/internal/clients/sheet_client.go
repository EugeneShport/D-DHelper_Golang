package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"battle-service/internal/storage"
	"battle-service/pkg/models"

	"github.com/google/uuid"
)

type APIGatewaySheetClient struct {
	gatewayURL *url.URL
	httpClient *http.Client
}

func NewAPIGatewaySheetClient(base string, httpClient *http.Client) (storage.SheetClient, error) {
	u, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DialContext: (&net.Dialer{
					Timeout:   3 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				TLSHandshakeTimeout: 3 * time.Second,
			},
		}
	}
	return &APIGatewaySheetClient{
		gatewayURL: u,
		httpClient: httpClient,
	}, nil
}

type sheetMonster struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MaxHP       int    `json:"maxHP"`
	AC          int    `json:"ac"`
	Str         int    `json:"str"`
	Dex         int    `json:"dex"`
	Con         int    `json:"con"`
	Int         int    `json:"int"`
	Wis         int    `json:"wis"`
	Cha         int    `json:"cha"`
	Experience  int    `json:"experience"`
	Description string `json:"description"`
}

func (c *APIGatewaySheetClient) GetMonster(ctx context.Context, monsterID uuid.UUID) (*models.MonsterData, error) {
	u := *c.gatewayURL
	u.Path = path.Join(u.Path, "/v1/monsters/", monsterID.String())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sheet client request failed: %w", err)
	}
	defer func() { io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("monster not found")
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("sheet service returned status %d", resp.StatusCode)
	}

	var sm sheetMonster
	if err := json.NewDecoder(resp.Body).Decode(&sm); err != nil {
		return nil, fmt.Errorf("decode sheet response: %w", err)
	}

	var id uuid.UUID
	if parsed, err := uuid.Parse(sm.ID); err == nil {
		id = parsed
	} else {
		// если id не парсится как UUID — генерируем пустой (zero) UUID,
		// но сохраняем остальные поля — это безопаснее чем возвращать ошибку
		id = uuid.Nil
	}

	md := &models.MonsterData{
		ID:          id,
		Name:        sm.Name,
		MaxHP:       sm.MaxHP,
		AC:          sm.AC,
		Str:         sm.Str,
		Dex:         sm.Dex,
		Con:         sm.Con,
		Int:         sm.Int,
		Wis:         sm.Wis,
		Cha:         sm.Cha,
		Experience:  sm.Experience,
		Description: sm.Description,
	}

	return md, nil
}

func (c *APIGatewaySheetClient) GetAllMonsters(ctx context.Context) ([]*models.MonsterData, error) {
	u := *c.gatewayURL
	u.Path = path.Join(u.Path, "/v1/monsters")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sheet client request failed: %w", err)
	}
	defer func() { io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("sheet service returned status %d", resp.StatusCode)
	}

	var list []sheetMonster
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode sheet response: %w", err)
	}

	out := make([]*models.MonsterData, 0, len(list))
	for _, sm := range list {
		var id uuid.UUID
		if parsed, err := uuid.Parse(sm.ID); err == nil {
			id = parsed
		} else {
			id = uuid.Nil
		}
		md := &models.MonsterData{
			ID:          id,
			Name:        sm.Name,
			MaxHP:       sm.MaxHP,
			AC:          sm.AC,
			Str:         sm.Str,
			Dex:         sm.Dex,
			Con:         sm.Con,
			Int:         sm.Int,
			Wis:         sm.Wis,
			Cha:         sm.Cha,
			Experience:  sm.Experience,
			Description: sm.Description,
		}
		out = append(out, md)
	}
	return out, nil
}

func (c *APIGatewaySheetClient) ValidateMonster(ctx context.Context, monsterID uuid.UUID) (bool, error) {
	_, err := c.GetMonster(ctx, monsterID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (c *APIGatewaySheetClient) SearchMonsters(ctx context.Context, query string) ([]*models.MonsterData, error) {
	all, err := c.GetAllMonsters(ctx)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return all, nil
	}
	var out []*models.MonsterData
	for _, m := range all {
		if strings.Contains(strings.ToLower(m.Name), q) {
			out = append(out, m)
		}
	}
	return out, nil
}

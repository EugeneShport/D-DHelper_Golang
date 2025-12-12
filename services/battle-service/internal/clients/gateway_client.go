package clients

import (
	"battle-service/pkg/models"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type GatewayClient interface {
	ValidateSession(ctx *gin.Context) (uuid.UUID, error)

	GetMonster(ctx *gin.Context, monsterID uuid.UUID) (*models.MonsterData, error)
	GetAllMonsters(ctx *gin.Context) ([]*models.MonsterData, error)
	SearchMonsters(ctx *gin.Context, query string) ([]*models.MonsterData, error)
	ValidateMonster(ctx *gin.Context, monsterID uuid.UUID) (bool, error)
}

type APIGatewayClient struct {
	baseURL    *url.URL
	httpClient *http.Client
}

func NewAPIGatewayClient(base string) (GatewayClient, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}

	return &APIGatewayClient{
		baseURL: u,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}, nil
}

//
//  AUTH VALIDATION
//

type sessionValidateResponse struct {
	UserID string `json:"userId"`
}

// ValidateSession — основной способ получить user_id.
func (c *APIGatewayClient) ValidateSession(ctx *gin.Context) (uuid.UUID, error) {
	sessionCookie, err := ctx.Request.Cookie("session_id")
	if err != nil {
		return uuid.Nil, fmt.Errorf("missing session cookie: %w", err)
	}

	u := *c.baseURL
	u.Path = path.Join(u.Path, "/v1/auth/validate")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return uuid.Nil, err
	}
	req.AddCookie(sessionCookie)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return uuid.Nil, fmt.Errorf("gateway returned %d", resp.StatusCode)
	}

	var body sessionValidateResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return uuid.Nil, err
	}

	uid, err := uuid.Parse(body.UserID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid userId in gateway response: %w", err)
	}

	return uid, nil
}

//
//  MONSTER CLIENT
//

type monsterResponse struct {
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

func (c *APIGatewayClient) GetMonster(ctx *gin.Context, monsterID uuid.UUID) (*models.MonsterData, error) {
	u := *c.baseURL
	u.Path = path.Join(u.Path, "/v1/monsters/", monsterID.String())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gateway request failed: %w", err)
	}
	defer func() { io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("monster not found")
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gateway returned %d", resp.StatusCode)
	}

	var m monsterResponse
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode monster: %w", err)
	}

	mid, _ := uuid.Parse(m.ID)
	return &models.MonsterData{
		ID:          mid,
		Name:        m.Name,
		MaxHP:       m.MaxHP,
		AC:          m.AC,
		Str:         m.Str,
		Dex:         m.Dex,
		Con:         m.Con,
		Int:         m.Int,
		Wis:         m.Wis,
		Cha:         m.Cha,
		Experience:  m.Experience,
		Description: m.Description,
	}, nil
}

func (c *APIGatewayClient) GetAllMonsters(ctx *gin.Context) ([]*models.MonsterData, error) {
	u := *c.baseURL
	u.Path = path.Join(u.Path, "/v1/monsters")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gateway request failed: %w", err)
	}
	defer func() { io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gateway returned %d", resp.StatusCode)
	}

	var list []monsterResponse
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode monsters: %w", err)
	}

	out := make([]*models.MonsterData, 0, len(list))
	for _, m := range list {
		mid, _ := uuid.Parse(m.ID)
		out = append(out, &models.MonsterData{
			ID:          mid,
			Name:        m.Name,
			MaxHP:       m.MaxHP,
			AC:          m.AC,
			Str:         m.Str,
			Dex:         m.Dex,
			Con:         m.Con,
			Int:         m.Int,
			Wis:         m.Wis,
			Cha:         m.Cha,
			Experience:  m.Experience,
			Description: m.Description,
		})
	}

	return out, nil
}

func (c *APIGatewayClient) SearchMonsters(ctx *gin.Context, query string) ([]*models.MonsterData, error) {
	all, err := c.GetAllMonsters(ctx)
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(query)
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

func (c *APIGatewayClient) ValidateMonster(ctx *gin.Context, monsterID uuid.UUID) (bool, error) {
	_, err := c.GetMonster(ctx, monsterID)
	if err != nil {
		if err.Error() == "monster not found" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

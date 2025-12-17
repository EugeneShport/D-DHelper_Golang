package handler

import (
	"api-gateway/internal/config"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"api-gateway/internal/service"
)

type RootHandler struct{}

func NewRootHandler() *RootHandler {
	return &RootHandler{}
}

// Health godoc
// @Summary Проверка живости gateway
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *RootHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Status — GET /status (проверка всех сервисов)

// Status godoc
// @Summary Проверка всех сервисов
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /status [get]
func (h *RootHandler) Status(c *gin.Context) {
	cfg := config.Load()
	status := map[string]string{
		"api_gateway": "ok",
		"sheet":       checkServiceHealth(cfg.SheetServiceURL+"/health", 2*time.Second),
		"battle":      checkServiceHealth(cfg.BattleServiceURL+"/health", 2*time.Second),
	}

	code := http.StatusOK
	for _, s := range status {
		if s != "ok" {
			code = http.StatusServiceUnavailable
			break
		}
	}

	c.JSON(code, status)
}

// Внутренняя функция проверки здоровья сервиса
func checkServiceHealth(url string, timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "error"
	}

	client := &http.Client{Timeout: timeout}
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

type Handlers struct {
	Root *RootHandler
	Auth *AuthHandler
	//Monsters *MonstersHandler
}

func NewHandlers(
	us *service.UserService,
	as *service.AuthService,
	// ms *service.MonstersService,
) *Handlers {
	return &Handlers{
		Root: NewRootHandler(),
		Auth: NewAuthHandler(us, as),
		//Monsters: NewMonstersHandler(ms),
	}
}

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"api-gateway/internal/config"
	"api-gateway/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockConfig создает тестовую конфигурацию
func MockConfig() *config.Config {
	return &config.Config{
		HTTPPort:         "8080",
		DatabaseURL:      "postgres://test:test@localhost:5432/testdb",
		SheetServiceURL:  "http://sheet-service-test:8082",
		BattleServiceURL: "http://battle-service-test:8081",
	}
}

func TestSetupRoutes_HealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handlers := &Handlers{
		Root: NewRootHandler(),
	}

	SetupRoutes(r, handlers, MockConfig(), &service.AuthService{})

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

func TestSetupRoutes_PublicRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := MockConfig()
	handlers := &Handlers{
		Root: NewRootHandler(),
		Auth: NewAuthHandler(nil, nil),
	}

	authService := &service.AuthService{}

	SetupRoutes(r, handlers, cfg, authService)

	// Тестируем только health (status требует сервисы)
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSetupRoutes_RegisterAndLoginRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := MockConfig()
	handlers := &Handlers{
		Root: NewRootHandler(),
		Auth: NewAuthHandler(nil, nil),
	}

	authService := &service.AuthService{}

	SetupRoutes(r, handlers, cfg, authService)

	// Проверяем, что роуты регистрации и логина существуют
	tests := []struct {
		method string
		path   string
	}{
		{"POST", "/v1/register"},
		{"POST", "/v1/login"},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		// Проверяем, что не 404 (хендлеры могут вернуть ошибку валидации)
		assert.NotEqual(t, http.StatusNotFound, w.Code,
			"Route %s %s should exist", tt.method, tt.path)
	}
}

func TestSetupRoutes_MetricsEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handlers := &Handlers{
		Root: NewRootHandler(),
	}

	SetupRoutes(r, handlers, MockConfig(), &service.AuthService{})

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Метрики Prometheus должны возвращать 200
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSetupRoutes_MiddlewareChain(t *testing.T) {
	// Этот тест проверяет, что middleware правильно подключены
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := MockConfig()
	handlers := &Handlers{
		Root: NewRootHandler(),
		Auth: NewAuthHandler(nil, nil),
	}

	authService := &service.AuthService{}

	SetupRoutes(r, handlers, cfg, authService)

	// OPTIONS запрос для проверки CORS
	req := httptest.NewRequest("OPTIONS", "/v1/register", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// CORS middleware должен обработать OPTIONS
	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "POST")
}

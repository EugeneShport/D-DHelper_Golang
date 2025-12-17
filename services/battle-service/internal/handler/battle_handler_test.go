// battle_handler_test.go
package handler

import (
	"battle-service/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TestBattleHandler_New проверяет создание обработчика
func TestBattleHandler_New(t *testing.T) {
	var battleService *service.BattleService
	var instanceService *service.InstanceService

	handler := NewBattleHandler(battleService, instanceService)

	if handler == nil {
		t.Fatal("NewBattleHandler returned nil")
	}

	if handler.service != battleService {
		t.Error("BattleService not set correctly")
	}

	if handler.instServ != instanceService {
		t.Error("InstanceService not set correctly")
	}
}

// TestBattleHandler_Methods проверяет наличие методов
func TestBattleHandler_Methods(t *testing.T) {
	handler := &BattleHandler{}

	// Проверяем что обработчик имеет нужные методы
	var _ interface {
		SaveResult(*gin.Context)
		GetResults(*gin.Context)
	} = handler

	t.Log("BattleHandler имеет требуемые методы")
}

// TestBattleHandler_ErrorHandling проверяет обработку ошибок
func TestBattleHandler_ErrorHandling(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Отсутствует user ID в заголовке", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/battle/test/save-result", nil)
		// Не устанавливаем заголовок X-User-Id
		c.Params = gin.Params{{Key: "instanceID", Value: "test"}}

		handler := &BattleHandler{}
		handler.SaveResult(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID, got %d", w.Code)
		}
	})

	t.Run("Невалидный UUID в параметре instanceID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/battle/invalid-uuid/save-result", nil)
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "instanceID", Value: "invalid-uuid"}}

		handler := &BattleHandler{}
		handler.SaveResult(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid UUID, got %d", w.Code)
		}
	})

	t.Run("Невалидный UUID в заголовке X-User-Id", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/battle/123e4567-e89b-12d3-a456-426614174001/save-result", nil)
		c.Request.Header.Set("X-User-Id", "invalid-uuid")
		c.Params = gin.Params{{Key: "instanceID", Value: "123e4567-e89b-12d3-a456-426614174001"}}

		handler := &BattleHandler{}
		handler.SaveResult(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for invalid user UUID, got %d", w.Code)
		}
	})
}

// TestBattleHandler_ParamParsing проверяет парсинг параметров
func TestBattleHandler_ParamParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Валидные UUID параметры", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		userIDStr := "123e4567-e89b-12d3-a456-426614174000"
		instanceIDStr := "123e4567-e89b-12d3-a456-426614174001"

		c.Request = httptest.NewRequest("POST", "/battle/"+instanceIDStr+"/save-result", nil)
		c.Request.Header.Set("X-User-Id", userIDStr)
		c.Params = gin.Params{{Key: "instanceID", Value: instanceIDStr}}

		userID, ok := GetUserID(c)
		if !ok {
			t.Error("Failed to get user ID from context")
		}

		instanceID, err := uuid.Parse(c.Param("instanceID"))
		if err != nil {
			t.Errorf("Failed to parse instance ID: %v", err)
		}

		expectedUserID := uuid.MustParse(userIDStr)
		expectedInstanceID := uuid.MustParse(instanceIDStr)

		if userID != expectedUserID {
			t.Errorf("Expected user ID %s, got %s", expectedUserID, userID)
		}

		if instanceID != expectedInstanceID {
			t.Errorf("Expected instance ID %s, got %s", expectedInstanceID, instanceID)
		}
	})
}

// TestBattleHandler_GetResults проверяет метод GetResults
func TestBattleHandler_GetResults(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("GetResults проверяет наличие user ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/battle/combat-results/test", nil)
		// Не устанавливаем заголовок X-User-Id
		c.Params = gin.Params{{Key: "resultId", Value: "test"}}

		handler := &BattleHandler{}
		handler.GetResults(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID in GetResults, got %d", w.Code)
		}
	})

	t.Run("GetResults проверяет параметр instanceID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/battle/invalid-uuid/save-result", nil)
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "instanceID", Value: "invalid-uuid"}}

		handler := &BattleHandler{}
		handler.GetResults(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid instance ID in GetResults, got %d", w.Code)
		}
	})
}

// TestBattleHandler_Integration проверяет интеграцию с Gin router
func TestBattleHandler_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Создаем реальные обработчики с nil зависимостями
	battleHandler := &BattleHandler{}

	// Регистрируем маршруты как в routes.go
	battle := router.Group("/api/v1/battle")
	{
		battle.POST("/:instanceID/save-result", battleHandler.SaveResult)
		battle.POST("/combat-results/:resultId", battleHandler.GetResults)
	}

	tests := []struct {
		name           string
		method         string
		path           string
		userIDHeader   string
		expectedStatus int
	}{
		{
			name:           "SaveResult без user ID",
			method:         "POST",
			path:           "/api/v1/battle/123e4567-e89b-12d3-a456-426614174001/save-result",
			userIDHeader:   "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "SaveResult с невалидным instance ID",
			method:         "POST",
			path:           "/api/v1/battle/invalid-uuid/save-result",
			userIDHeader:   "123e4567-e89b-12d3-a456-426614174000",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "GetResults без user ID",
			method:         "POST",
			path:           "/api/v1/battle/combat-results/test-result",
			userIDHeader:   "",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.userIDHeader != "" {
				req.Header.Set("X-User-Id", tt.userIDHeader)
			}

			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s: Expected status %d, got %d", tt.name, tt.expectedStatus, w.Code)
			}
		})
	}
}

// TestBattleHandler_ResponseFormat проверяет формат ответов
func TestBattleHandler_ResponseFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Формат ответа при ошибке валидации UUID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/battle/invalid-uuid/save-result", nil)
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "instanceID", Value: "invalid-uuid"}}

		handler := &BattleHandler{}
		handler.SaveResult(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}

		contentType := w.Header().Get("Content-Type")
		if contentType != "application/json; charset=utf-8" {
			t.Errorf("Expected JSON content type, got %s", contentType)
		}

		body := w.Body.String()
		if body == "" || body == "{}" {
			t.Error("Expected error message in response body")
		}
	})
}

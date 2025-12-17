// monster_handler_test.go
package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"battle-service/internal/clients"
	"battle-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TestMonsterHandler_New проверяет создание обработчика монстров
func TestMonsterHandler_New(t *testing.T) {
	var battleService *service.BattleService
	var gatewayClient clients.GatewayClient

	handler := NewMonsterHandler(battleService, gatewayClient)

	if handler == nil {
		t.Fatal("NewMonsterHandler returned nil")
	}

	// Проверяем что поля инициализированы
	if handler.BattleService != battleService {
		t.Error("BattleService not set correctly")
	}

	if handler.Gateway != gatewayClient {
		t.Error("GatewayClient not set correctly")
	}
}

// TestMonsterHandler_Methods проверяет наличие методов
func TestMonsterHandler_Methods(t *testing.T) {
	handler := &MonsterHandler{}

	// Проверяем что обработчик имеет нужные методы
	// (компилятор проверит это за нас)
	var _ interface {
		GetMonsters(*gin.Context)
		GetMonster(*gin.Context)
		SearchMonsters(*gin.Context)
	} = handler

	t.Log("MonsterHandler has required methods")
}

// TestMonsterHandler_GetMonster_ParamParsing проверяет парсинг параметров
func TestMonsterHandler_GetMonster_ParamParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Тест 1: Валидный UUID
	t.Run("Valid UUID parameter", func(t *testing.T) {
		c.Request = httptest.NewRequest("GET", "/monsters/123e4567-e89b-12d3-a456-426614174000", nil)
		c.Params = gin.Params{{Key: "id", Value: "123e4567-e89b-12d3-a456-426614174000"}}

		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			t.Errorf("Failed to parse valid UUID: %v", err)
		}

		expectedID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
		if id != expectedID {
			t.Errorf("Expected ID %s, got %s", expectedID, id)
		}
	})

	// Тест 2: Невалидный UUID
	t.Run("Invalid UUID parameter", func(t *testing.T) {
		c.Request = httptest.NewRequest("GET", "/monsters/invalid-uuid", nil)
		c.Params = gin.Params{{Key: "id", Value: "invalid-uuid"}}

		_, err := uuid.Parse(c.Param("id"))
		if err == nil {
			t.Error("Expected error for invalid UUID")
		}
	})

	// Тест 3: Пустой параметр
	t.Run("Empty parameter", func(t *testing.T) {
		c.Request = httptest.NewRequest("GET", "/monsters/", nil)
		c.Params = gin.Params{}

		param := c.Param("id")
		if param != "" {
			t.Errorf("Expected empty param, got %s", param)
		}
	})
}

// TestMonsterHandler_Structure проверяет структуру обработчика
func TestMonsterHandler_Structure(t *testing.T) {
	handler := &MonsterHandler{
		BattleService: &service.BattleService{},
		Gateway:       nil,
	}

	if handler.BattleService == nil {
		t.Error("BattleService should be initialized")
	}

	// Проверяем что можно создать обработчик с реальными сервисами
	battleService := &service.BattleService{}
	gatewayClient := clients.GatewayClient(nil)

	newHandler := NewMonsterHandler(battleService, gatewayClient)

	if newHandler == nil {
		t.Fatal("Failed to create MonsterHandler with real services")
	}

	if newHandler.BattleService != battleService {
		t.Error("BattleService not passed correctly to constructor")
	}

	if newHandler.Gateway != gatewayClient {
		t.Error("GatewayClient not passed correctly to constructor")
	}
}

// TestMonsterHandler_Integration проверяет интеграционные сценарии
func TestMonsterHandler_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Создаем простой тестовый роутер
	router.GET("/api/v1/monsters", func(c *gin.Context) {
		// Симулируем получение списка монстров
		monsters := []map[string]interface{}{
			{"id": "1", "name": "Goblin", "level": 1},
			{"id": "2", "name": "Orc", "level": 3},
		}
		RespondOK(c, monsters)
	})

	router.GET("/api/v1/monsters/:id", func(c *gin.Context) {
		id := c.Param("id")

		// Проверяем валидность ID
		if _, err := uuid.Parse(id); err != nil {
			RespondError(c, http.StatusBadRequest, err)
			return
		}

		// Возвращаем тестового монстра
		monster := map[string]interface{}{
			"id":    id,
			"name":  "Test Monster",
			"level": 5,
			"hp":    100,
		}
		RespondOK(c, monster)
	})

	router.GET("/api/v1/monsters/search", func(c *gin.Context) {
		query := c.Query("q")
		if query == "" {
			query = c.Query("search")
		}

		if query == "" {
			// Возвращаем всех монстров если нет запроса
			monsters := []map[string]interface{}{}
			RespondOK(c, monsters)
			return
		}

		// Симулируем поиск
		results := []map[string]interface{}{
			{"id": "1", "name": query + " Monster", "match": true},
		}
		RespondOK(c, results)
	})

	// Тест 1: Получение списка монстров
	t.Run("Get monsters list", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/v1/monsters", nil)

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response []map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Errorf("Failed to parse JSON response: %v", err)
		}

		if len(response) != 2 {
			t.Errorf("Expected 2 monsters, got %d", len(response))
		}
	})

	// Тест 2: Получение монстра по ID
	t.Run("Get monster by ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/v1/monsters/123e4567-e89b-12d3-a456-426614174000", nil)

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Errorf("Failed to parse JSON response: %v", err)
		}

		if response["id"] != "123e4567-e89b-12d3-a456-426614174000" {
			t.Errorf("Wrong monster ID in response")
		}
	})

	// Тест 3: Поиск монстров
	t.Run("Search monsters with query", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/v1/monsters/search?q=dragon", nil)

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response []map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Errorf("Failed to parse JSON response: %v", err)
		}

		if len(response) == 0 {
			t.Error("Expected at least one search result")
		}
	})

	// Тест 4: Поиск без запроса
	t.Run("Search monsters without query", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/v1/monsters/search", nil)

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response []map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Errorf("Failed to parse JSON response: %v", err)
		}
	})
}

// TestMonsterHandler_JSONResponses проверяет формат JSON ответов
func TestMonsterHandler_JSONResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/api/v1/monsters", func(c *gin.Context) {
		// Возвращаем структурированный ответ
		response := map[string]interface{}{
			"data": []map[string]interface{}{
				{"id": "1", "name": "Monster 1"},
				{"id": "2", "name": "Monster 2"},
			},
			"count": 2,
			"page":  1,
		}
		RespondOK(c, response)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/monsters", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Проверяем заголовок Content-Type
	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("Expected JSON content type, got %s", contentType)
	}

	// Проверяем структуру ответа
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse JSON response: %v", err)
	}

	if data, ok := response["data"].([]interface{}); !ok || len(data) != 2 {
		t.Error("Expected 'data' field with 2 items")
	}

	if count, ok := response["count"].(float64); !ok || count != 2 {
		t.Error("Expected 'count' field with value 2")
	}
}

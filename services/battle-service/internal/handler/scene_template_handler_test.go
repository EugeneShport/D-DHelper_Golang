// scene_template_handler_test.go
package handler

import (
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TestSceneTemplateHandler_New проверяет создание обработчика
func TestSceneTemplateHandler_New(t *testing.T) {
	var sceneService *service.SceneService

	handler := NewSceneTemplateHandler(sceneService)

	if handler == nil {
		t.Fatal("NewSceneTemplateHandler returned nil")
	}

	if handler.service != sceneService {
		t.Error("SceneService not set correctly")
	}
}

// TestSceneTemplateHandler_Methods проверяет наличие методов
func TestSceneTemplateHandler_Methods(t *testing.T) {
	handler := &SceneTemplateHandler{}

	// Проверяем что обработчик имеет все методы
	var _ interface {
		CreateSceneTemplate(*gin.Context)
		UpdateSceneTemplate(*gin.Context)
		GetSceneTemplateByID(*gin.Context)
		ListMyTemplates(*gin.Context)
		ListAvailableTemplates(*gin.Context)
		DeleteTemplate(*gin.Context)
	} = handler

	t.Log("SceneTemplateHandler имеет все требуемые методы")
}

// TestSceneTemplateHandler_ParamParsing проверяет парсинг параметров
func TestSceneTemplateHandler_ParamParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		paramName   string
		paramValue  string
		shouldError bool
	}{
		{
			name:        "Валидный UUID",
			paramName:   "templateID",
			paramValue:  "123e4567-e89b-12d3-a456-426614174000",
			shouldError: false,
		},
		{
			name:        "Невалидный UUID",
			paramName:   "templateID",
			paramValue:  "invalid-uuid",
			shouldError: true,
		},
		{
			name:        "Пустой параметр",
			paramName:   "templateID",
			paramValue:  "",
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest("GET", "/templates/"+tt.paramValue, nil)
			c.Params = gin.Params{{Key: tt.paramName, Value: tt.paramValue}}

			// В обработчике вызывается uuid.Parse(c.Param("templateID"))
			_, err := uuid.Parse(c.Param(tt.paramName))

			if tt.shouldError && err == nil {
				t.Error("Expected error for invalid UUID")
			}

			if !tt.shouldError && err != nil {
				t.Errorf("Did not expect error for valid UUID: %v", err)
			}
		})
	}
}

// TestSceneTemplateHandler_JSONParsing проверяет парсинг JSON
func TestSceneTemplateHandler_JSONParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		jsonBody   string
		shouldBind bool
		bindError  string
	}{
		{
			name:       "Валидный JSON для CreateSceneTemplate",
			jsonBody:   `{"name": "Test Template", "maxPlayers": 4, "monsters": [{"id": "123e4567-e89b-12d3-a456-426614174001", "count": 3}]}`,
			shouldBind: true,
			bindError:  "",
		},
		{
			name:       "Невалидный JSON",
			jsonBody:   `{invalid json}`,
			shouldBind: false,
			bindError:  "invalid JSON",
		},
		{
			name:       "JSON с отсутствующими обязательными полями",
			jsonBody:   `{"name": "Test Template"}`,
			shouldBind: false, // Не пройдет валидацию binding:"required"
			bindError:  "required",
		},
		{
			name:       "JSON только с обязательными полями",
			jsonBody:   `{"name": "Test", "maxPlayers": 4, "monsters": []}`,
			shouldBind: true,
			bindError:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest("POST", "/templates", strings.NewReader(tt.jsonBody))
			c.Request.Header.Set("Content-Type", "application/json")

			var input dto.CreateSceneTemplateDTO
			err := c.ShouldBindJSON(&input)

			if tt.shouldBind {
				if err != nil {
					t.Errorf("Expected successful JSON binding, got error: %v", err)
				}
			} else {
				if err == nil {
					t.Error("Expected JSON binding error, got success")
				}
			}
		})
	}
}

// TestSceneTemplateHandler_ErrorHandling проверяет обработку ошибок
func TestSceneTemplateHandler_ErrorHandling(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("GetSceneTemplateByID с невалидным UUID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("GET", "/templates/invalid-uuid", nil)
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "templateID", Value: "invalid-uuid"}}

		handler := &SceneTemplateHandler{}
		handler.GetSceneTemplateByID(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid UUID, got %d", w.Code)
		}
	})

	t.Run("GetSceneTemplateByID без user ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("GET", "/templates/123e4567-e89b-12d3-a456-426614174000", nil)
		// Не устанавливаем заголовок X-User-Id
		c.Params = gin.Params{{Key: "templateID", Value: "123e4567-e89b-12d3-a456-426614174000"}}

		handler := &SceneTemplateHandler{}
		handler.GetSceneTemplateByID(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID, got %d", w.Code)
		}
	})

	t.Run("DeleteTemplate с невалидным UUID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("DELETE", "/templates/invalid-uuid", nil)
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "templateID", Value: "invalid-uuid"}}

		handler := &SceneTemplateHandler{}
		handler.DeleteTemplate(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid UUID, got %d", w.Code)
		}
	})

	t.Run("CreateSceneTemplate без user ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/templates", strings.NewReader(`{"name": "Test", "maxPlayers": 4, "monsters": []}`))
		c.Request.Header.Set("Content-Type", "application/json")
		// Не устанавливаем заголовок X-User-Id

		handler := &SceneTemplateHandler{}
		handler.CreateSceneTemplate(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID, got %d", w.Code)
		}
	})

	t.Run("CreateSceneTemplate с невалидным JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("POST", "/templates", strings.NewReader(`{invalid json}`))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")

		handler := &SceneTemplateHandler{}
		handler.CreateSceneTemplate(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid JSON, got %d", w.Code)
		}
	})
}

// TestSceneTemplateHandler_MethodsExecution проверяет выполнение методов
func TestSceneTemplateHandler_MethodsExecution(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("ListMyTemplates без user ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("GET", "/templates/", nil)
		// Не устанавливаем заголовок X-User-Id

		handler := &SceneTemplateHandler{}
		handler.ListMyTemplates(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID, got %d", w.Code)
		}
	})

	t.Run("ListAvailableTemplates без user ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("GET", "/templates/available", nil)
		// Не устанавливаем заголовок X-User-Id

		handler := &SceneTemplateHandler{}
		handler.ListAvailableTemplates(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID, got %d", w.Code)
		}
	})

	t.Run("UpdateSceneTemplate с невалидным UUID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("PATCH", "/templates/invalid-uuid", strings.NewReader(`{"name": "Updated"}`))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "templateID", Value: "invalid-uuid"}}

		handler := &SceneTemplateHandler{}
		handler.UpdateSceneTemplate(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid UUID, got %d", w.Code)
		}
	})

	t.Run("UpdateSceneTemplate без user ID", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("PATCH", "/templates/123e4567-e89b-12d3-a456-426614174000", strings.NewReader(`{"name": "Updated"}`))
		c.Request.Header.Set("Content-Type", "application/json")
		// Не устанавливаем заголовок X-User-Id
		c.Params = gin.Params{{Key: "templateID", Value: "123e4567-e89b-12d3-a456-426614174000"}}

		handler := &SceneTemplateHandler{}
		handler.UpdateSceneTemplate(c)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing user ID, got %d", w.Code)
		}
	})

	t.Run("UpdateSceneTemplate с невалидным JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request = httptest.NewRequest("PATCH", "/templates/123e4567-e89b-12d3-a456-426614174000", strings.NewReader(`{invalid json}`))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Request.Header.Set("X-User-Id", "123e4567-e89b-12d3-a456-426614174000")
		c.Params = gin.Params{{Key: "templateID", Value: "123e4567-e89b-12d3-a456-426614174000"}}

		handler := &SceneTemplateHandler{}
		handler.UpdateSceneTemplate(c)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for invalid JSON, got %d", w.Code)
		}
	})
}

// TestSceneTemplateHandler_ResponseFormat проверяет формат ответов
func TestSceneTemplateHandler_ResponseFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		method         string
		path           string
		userIDHeader   string
		contentType    string
		body           string
		expectedStatus int
		checkBody      bool
	}{
		{
			name:           "Ошибка валидации UUID",
			method:         "GET",
			path:           "/templates/invalid-uuid",
			userIDHeader:   "123e4567-e89b-12d3-a456-426614174000",
			expectedStatus: http.StatusBadRequest,
			checkBody:      true,
		},
		{
			name:           "Ошибка отсутствия user ID",
			method:         "GET",
			path:           "/templates/123e4567-e89b-12d3-a456-426614174000",
			userIDHeader:   "",
			expectedStatus: http.StatusUnauthorized,
			checkBody:      true,
		},
		{
			name:           "Ошибка валидации JSON",
			method:         "POST",
			path:           "/templates",
			userIDHeader:   "123e4567-e89b-12d3-a456-426614174000",
			contentType:    "application/json",
			body:           `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
			checkBody:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest(tt.method, tt.path, nil)
			if tt.userIDHeader != "" {
				c.Request.Header.Set("X-User-Id", tt.userIDHeader)
			}
			if tt.contentType != "" {
				c.Request.Header.Set("Content-Type", tt.contentType)
			}
			if tt.body != "" {
				c.Request.Body = &testBody{data: tt.body}
			}

			// Устанавливаем параметры для GET/DELETE запросов
			if tt.method == "GET" && strings.Contains(tt.path, "/templates/") {
				parts := strings.Split(tt.path, "/")
				if len(parts) > 2 {
					c.Params = gin.Params{{Key: "templateID", Value: parts[2]}}
				}
			}

			handler := &SceneTemplateHandler{}

			switch tt.method {
			case "GET":
				if strings.Contains(tt.path, "/available") {
					handler.ListAvailableTemplates(c)
				} else if strings.Contains(tt.path, "/templates/") && !strings.Contains(tt.path, "/available") {
					handler.GetSceneTemplateByID(c)
				} else {
					handler.ListMyTemplates(c)
				}
			case "POST":
				handler.CreateSceneTemplate(c)
			case "PATCH":
				handler.UpdateSceneTemplate(c)
			case "DELETE":
				handler.DeleteTemplate(c)
			}

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.checkBody {
				contentType := w.Header().Get("Content-Type")
				if contentType != "application/json; charset=utf-8" {
					t.Errorf("Expected JSON content type, got %s", contentType)
				}

				body := w.Body.String()
				if body == "" || body == "{}" {
					t.Error("Expected error message in response body")
				}
			}
		})
	}
}

// Вспомогательная структура для тела запроса
type testBody struct {
	data string
	pos  int
}

func (t *testBody) Read(p []byte) (n int, err error) {
	if t.pos >= len(t.data) {
		return 0, nil
	}
	n = copy(p, t.data[t.pos:])
	t.pos += n
	return n, nil
}

func (t *testBody) Close() error {
	return nil
}

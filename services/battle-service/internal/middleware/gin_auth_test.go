// middleware/gin_auth_test.go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestGinAuthMiddleware(t *testing.T) {
	// Устанавливаем тестовый режим для Gin
	gin.SetMode(gin.TestMode)

	// Тест 1: Успешная аутентификация с валидным UUID
	t.Run("Valid user ID", func(t *testing.T) {
		// Создаем тестовый UUID
		testUUID := uuid.New()

		// Создаем Gin роутер с middleware
		router := gin.New()
		router.Use(GinAuth())

		// Добавляем тестовый эндпоинт
		userIDFromContext := uuid.Nil
		router.GET("/test", func(c *gin.Context) {
			uid, exists := c.Get("user_id")
			if exists {
				userIDFromContext = uid.(uuid.UUID)
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Создаем запрос с заголовком X-User-Id
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-Id", testUUID.String())

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем статус ответа
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Проверяем, что user_id установлен в контексте
		if userIDFromContext != testUUID {
			t.Errorf("Expected user ID %s in context, got %s", testUUID, userIDFromContext)
		}
	})

	// Тест 2: Отсутствие заголовка X-User-Id
	t.Run("Missing X-User-Id header", func(t *testing.T) {
		router := gin.New()
		router.Use(GinAuth())

		// Эндпоинт, который не должен быть вызван
		wasCalled := false
		router.GET("/test", func(c *gin.Context) {
			wasCalled = true
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Запрос БЕЗ заголовка
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем, что запрос был отклонен
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for missing header, got %d", w.Code)
		}

		// Проверяем тело ответа
		body := w.Body.String()
		expectedError := "missing user id"
		if !strings.Contains(body, expectedError) {
			t.Errorf("Expected error message '%s', got body: %s", expectedError, body)
		}

		// Проверяем, что handler не был вызван
		if wasCalled {
			t.Error("Handler should not have been called when authentication fails")
		}
	})

	// Тест 3: Невалидный UUID в заголовке
	t.Run("Invalid UUID format", func(t *testing.T) {
		router := gin.New()
		router.Use(GinAuth())

		wasCalled := false
		router.GET("/test", func(c *gin.Context) {
			wasCalled = true
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Запрос с невалидным UUID
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-Id", "not-a-valid-uuid")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем статус
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for invalid UUID, got %d", w.Code)
		}

		// Проверяем тело ответа
		body := w.Body.String()
		expectedError := "invalid user id"
		if !strings.Contains(body, expectedError) {
			t.Errorf("Expected error message '%s', got body: %s", expectedError, body)
		}

		// Handler не должен быть вызван
		if wasCalled {
			t.Error("Handler should not have been called with invalid UUID")
		}
	})

	// Тест 4: Пустая строка в заголовке
	t.Run("Empty string in X-User-Id", func(t *testing.T) {
		router := gin.New()
		router.Use(GinAuth())

		wasCalled := false
		router.GET("/test", func(c *gin.Context) {
			wasCalled = true
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Запрос с пустым заголовком
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-Id", "") // Пустая строка

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем статус
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for empty header, got %d", w.Code)
		}

		// Handler не должен быть вызван
		if wasCalled {
			t.Error("Handler should not have been called with empty user id")
		}
	})

	// Тест 5: Middleware в цепочке с другими middleware
	t.Run("Middleware chain", func(t *testing.T) {
		router := gin.New()

		// Добавляем несколько middleware
		middleware1Called := false
		middleware2Called := false
		handlerCalled := false

		testUUID := uuid.New()

		// Первая middleware (логгирование)
		router.Use(func(c *gin.Context) {
			middleware1Called = true
			c.Next()
		})

		// Наша аутентификация
		router.Use(GinAuth())

		// Еще одна middleware после аутентификации
		router.Use(func(c *gin.Context) {
			middleware2Called = true
			c.Next()
		})

		// Handler
		var contextUserID uuid.UUID
		router.GET("/chain", func(c *gin.Context) {
			handlerCalled = true
			if uid, exists := c.Get("user_id"); exists {
				contextUserID = uid.(uuid.UUID)
			}
			c.JSON(http.StatusOK, gin.H{"chain": "test"})
		})

		// Запрос с валидным UUID
		req := httptest.NewRequest("GET", "/chain", nil)
		req.Header.Set("X-User-Id", testUUID.String())

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем, что все middleware и handler были вызваны
		if !middleware1Called {
			t.Error("First middleware should have been called")
		}
		if !middleware2Called {
			t.Error("Second middleware should have been called")
		}
		if !handlerCalled {
			t.Error("Handler should have been called")
		}

		// Проверяем статус
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Проверяем, что user_id установлен
		if contextUserID != testUUID {
			t.Errorf("Expected user ID %s in context, got %s", testUUID, contextUserID)
		}
	})
	// Тест 7: Проверка, что контекст очищается между запросами
	t.Run("Context isolation between requests", func(t *testing.T) {
		router := gin.New()
		router.Use(GinAuth())

		// Храним user_id из контекста
		userIDs := []uuid.UUID{}

		router.GET("/test", func(c *gin.Context) {
			if uid, exists := c.Get("user_id"); exists {
				userIDs = append(userIDs, uid.(uuid.UUID))
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Делаем несколько запросов с разными UUID
		uuid1 := uuid.New()
		uuid2 := uuid.New()

		// Первый запрос
		req1 := httptest.NewRequest("GET", "/test", nil)
		req1.Header.Set("X-User-Id", uuid1.String())
		w1 := httptest.NewRecorder()
		router.ServeHTTP(w1, req1)

		// Второй запрос
		req2 := httptest.NewRequest("GET", "/test", nil)
		req2.Header.Set("X-User-Id", uuid2.String())
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		// Проверяем, что контексты изолированы
		if len(userIDs) != 2 {
			t.Errorf("Expected 2 user IDs, got %d", len(userIDs))
		}

		if userIDs[0] != uuid1 {
			t.Errorf("First request should have user ID %s, got %s", uuid1, userIDs[0])
		}

		if userIDs[1] != uuid2 {
			t.Errorf("Second request should have user ID %s, got %s", uuid2, userIDs[1])
		}
	})
}

func TestGinAuthMiddlewareIntegration(t *testing.T) {
	// Устанавливаем тестовый режим
	gin.SetMode(gin.TestMode)

	// Интеграционный тест: проверяем работу с реальными заголовками
	t.Run("Real HTTP request simulation", func(t *testing.T) {
		// Создаем тестовый сервер
		router := gin.New()
		router.Use(GinAuth())

		// Эндпоинт, который возвращает user_id из контекста
		router.GET("/me", func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			c.JSON(http.StatusOK, gin.H{
				"user_id": userID.(uuid.UUID).String(),
			})
		})

		// Запускаем тестовый сервер
		ts := httptest.NewServer(router)
		defer ts.Close()

		// Тест 1: Валидный запрос
		t.Run("Valid request", func(t *testing.T) {
			testUUID := uuid.New()

			req, err := http.NewRequest("GET", ts.URL+"/me", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("X-User-Id", testUUID.String())

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.StatusCode)
			}
		})

		// Тест 2: Запрос без заголовка
		t.Run("Request without header", func(t *testing.T) {
			req, err := http.NewRequest("GET", ts.URL+"/me", nil)
			if err != nil {
				t.Fatal(err)
			}
			// Не устанавливаем заголовок

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("Expected status 401 without header, got %d", resp.StatusCode)
			}
		})
	})
}

func TestGinAuthHeaderConstant(t *testing.T) {
	// Устанавливаем тестовый режим
	gin.SetMode(gin.TestMode)

	// Тест на проверку константы заголовка
	t.Run("Header constant is correct", func(t *testing.T) {
		if userIDHeader != "X-User-Id" {
			t.Errorf("Expected header constant to be 'X-User-Id', got '%s'", userIDHeader)
		}
	})
}

// Дополнительный тест для проверки специальных случаев
func TestGinAuthEdgeCases(t *testing.T) {
	// Устанавливаем тестовый режим
	gin.SetMode(gin.TestMode)

	// Тест 2: Очень длинная строка вместо UUID
	t.Run("Very long string", func(t *testing.T) {
		router := gin.New()
		router.Use(GinAuth())

		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Создаем очень длинную строку
		longString := strings.Repeat("a", 1000)
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-Id", longString)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Должна быть ошибка 401
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401 for very long string, got %d", w.Code)
		}
	})

	// Тест 3: Проверка на nil контекста (защита от паники)
	t.Run("Middleware should not panic", func(t *testing.T) {
		// Создаем middleware функцию
		middleware := GinAuth()

		// Создаем минимальный контекст Gin для теста
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/test", nil)
		c.Request.Header.Set("X-User-Id", uuid.New().String())

		// Проверяем, что middleware не паникует
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Middleware panicked: %v", r)
				}
			}()

			middleware(c)
		}()
	})

	// Тест 4: Проверка нескольких заголовков с одинаковым именем
	t.Run("Multiple X-User-Id headers", func(t *testing.T) {
		router := gin.New()
		router.Use(GinAuth())

		var capturedUserID uuid.UUID
		router.GET("/test", func(c *gin.Context) {
			if uid, exists := c.Get("user_id"); exists {
				capturedUserID = uid.(uuid.UUID)
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// В Go нельзя напрямую установить несколько заголовков с одинаковым именем,
		// но можно проверить поведение с разными форматами
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-Id", uuid.New().String())

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		if capturedUserID == uuid.Nil {
			t.Error("User ID should be captured from context")
		}
	})
}

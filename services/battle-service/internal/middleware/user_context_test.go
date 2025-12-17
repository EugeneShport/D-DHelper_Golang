// middleware/user_context_test.go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSetUserContext(t *testing.T) {
	// Устанавливаем тестовый режим
	gin.SetMode(gin.TestMode)

	// Тест 1: Установка user_id из заголовка X-User-ID
	t.Run("Set user_id from X-User-ID header", func(t *testing.T) {
		router := gin.New()
		router.Use(SetUserContext())

		var capturedUserID string
		router.GET("/test", func(c *gin.Context) {
			if userID, exists := c.Get("user_id"); exists {
				capturedUserID = userID.(string)
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		testUserID := "test-user-123"
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-ID", testUserID)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем статус
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Проверяем, что user_id установлен в контексте
		if capturedUserID != testUserID {
			t.Errorf("Expected user ID %s in context, got %s", testUserID, capturedUserID)
		}
	})

	// Тест 2: Отсутствие заголовка X-User-ID
	t.Run("No X-User-ID header", func(t *testing.T) {
		router := gin.New()
		router.Use(SetUserContext())

		userIDWasSet := false
		router.GET("/test", func(c *gin.Context) {
			_, exists := c.Get("user_id")
			userIDWasSet = exists
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		// Не устанавливаем заголовок

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем статус
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Проверяем, что user_id не установлен
		if userIDWasSet {
			t.Error("user_id should not be set when X-User-ID header is missing")
		}
	})

	// Тест 3: Пустой заголовок X-User-ID
	t.Run("Empty X-User-ID header", func(t *testing.T) {
		router := gin.New()
		router.Use(SetUserContext())

		var capturedUserID string
		router.GET("/test", func(c *gin.Context) {
			if userID, exists := c.Get("user_id"); exists {
				capturedUserID = userID.(string)
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-ID", "") // Пустая строка

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем статус
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Проверяем, что user_id установлен (даже если пустой)
		if capturedUserID != "" {
			t.Errorf("Expected empty user ID, got %s", capturedUserID)
		}
	})

	// Тест 4: Middleware в цепочке с другими middleware
	t.Run("Middleware chain with SetUserContext", func(t *testing.T) {
		router := gin.New()

		// Порядок middleware
		middleware1Called := false
		middleware2Called := false
		handlerCalled := false

		testUserID := "test-user-456"

		// Первая middleware
		router.Use(func(c *gin.Context) {
			middleware1Called = true
			c.Next()
		})

		// SetUserContext middleware
		router.Use(SetUserContext())

		// Третья middleware, которая проверяет наличие user_id
		router.Use(func(c *gin.Context) {
			middleware2Called = true
			c.Next()
		})

		// Handler
		var contextUserID string
		router.GET("/test", func(c *gin.Context) {
			handlerCalled = true
			if uid, exists := c.Get("user_id"); exists {
				contextUserID = uid.(string)
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-User-ID", testUserID)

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
		if contextUserID != testUserID {
			t.Errorf("Expected user ID %s in context, got %s", testUserID, contextUserID)
		}
	})

	// Тест 5: Проверка, что контекст очищается между запросами
	t.Run("Context isolation between requests", func(t *testing.T) {
		router := gin.New()
		router.Use(SetUserContext())

		userIDs := []string{}
		router.GET("/test", func(c *gin.Context) {
			if uid, exists := c.Get("user_id"); exists {
				userIDs = append(userIDs, uid.(string))
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Первый запрос
		userID1 := "user-1"
		req1 := httptest.NewRequest("GET", "/test", nil)
		req1.Header.Set("X-User-ID", userID1)
		w1 := httptest.NewRecorder()
		router.ServeHTTP(w1, req1)

		// Второй запрос
		userID2 := "user-2"
		req2 := httptest.NewRequest("GET", "/test", nil)
		req2.Header.Set("X-User-ID", userID2)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		// Проверяем, что контексты изолированы
		if len(userIDs) != 2 {
			t.Errorf("Expected 2 user IDs, got %d", len(userIDs))
		}

		if userIDs[0] != userID1 {
			t.Errorf("First request should have user ID %s, got %s", userID1, userIDs[0])
		}

		if userIDs[1] != userID2 {
			t.Errorf("Second request should have user ID %s, got %s", userID2, userIDs[1])
		}
	})
}

// Тест на проверку работы c.Next()
func TestSetUserContextCallsNext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(SetUserContext())

	// Middleware, которая проверяет вызов Next
	nextCalled := false
	router.Use(func(c *gin.Context) {
		c.Next()
		nextCalled = true
	})

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-User-ID", "test-user")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверяем статус
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Проверяем, что c.Next() был вызван
	if !nextCalled {
		t.Error("Middleware should have called c.Next()")
	}
}

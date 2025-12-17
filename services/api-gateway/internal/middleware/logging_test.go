// logging_test.go

package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// captureStdout перехватывает вывод fmt.Printf/fmt.Println
func captureStdout(f func()) string {
	// Сохраняем оригинальный stdout
	old := os.Stdout
	// Создаем pipe для перехвата
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Выполняем функцию
	f()

	// Восстанавливаем stdout
	w.Close()
	os.Stdout = old

	// Читаем вывод
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestGinLogger_Middleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(GinLogger())

	router.GET("/api/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest("GET", "/api/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"

	w := httptest.NewRecorder()

	output := captureStdout(func() {
		router.ServeHTTP(w, req)
	})

	// Проверяем базовый вывод
	assert.Contains(t, output, "Входящий запрос:")
	assert.Contains(t, output, "Method=GET")
	assert.Contains(t, output, "Path=/api/test")
	assert.Contains(t, output, "ClientIP=192.168.1.1")
	assert.Contains(t, output, "Статус ответа: 200")

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGinLogger_ErrorResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(GinLogger())

	router.GET("/error", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
	})

	req := httptest.NewRequest("GET", "/error", nil)
	req.RemoteAddr = "127.0.0.1:12345"

	w := httptest.NewRecorder()

	output := captureStdout(func() {
		router.ServeHTTP(w, req)
	})

	assert.Contains(t, output, "Статус ответа: 500")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGinLogger_HeadersOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(GinLogger())

	router.GET("/headers", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest("GET", "/headers", nil)
	req.RemoteAddr = "192.168.1.1:8080"
	req.Header.Set("User-Agent", "TestAgent/1.0")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Custom-Header", "test-value")

	w := httptest.NewRecorder()

	output := captureStdout(func() {
		router.ServeHTTP(w, req)
	})

	// Проверяем вывод заголовков
	assert.Contains(t, output, "Заголовки:")
	assert.Contains(t, output, "User-Agent:")
	assert.Contains(t, output, "Content-Type:")
	assert.Contains(t, output, "X-Custom-Header:")

	// Проверяем значения заголовков (они выводятся в формате [value])
	assert.Contains(t, output, "[TestAgent/1.0]")
	assert.Contains(t, output, "[application/json]")
	assert.Contains(t, output, "[test-value]")

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGinLogger_DifferentMethods(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(GinLogger())

	// Настраиваем маршруты для разных методов
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"method": "GET"})
	})

	router.POST("/test", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"method": "POST"})
	})

	router.PUT("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"method": "PUT"})
	})

	router.DELETE("/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	tests := []struct {
		name   string
		method string
		status int
	}{
		{"GET", "GET", http.StatusOK},
		{"POST", "POST", http.StatusCreated},
		{"PUT", "PUT", http.StatusOK},
		{"DELETE", "DELETE", http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/test", nil)
			req.RemoteAddr = "10.0.0.1:1234"

			w := httptest.NewRecorder()

			output := captureStdout(func() {
				router.ServeHTTP(w, req)
			})

			// Проверяем вывод
			assert.Contains(t, output, "Method="+tt.method)
			assert.Contains(t, output, "Path=/test")
			assert.Contains(t, output, "Статус ответа: ")

			// Проверяем конкретный статус
			statusStr := "Статус ответа: " + string(rune('0'+tt.status/100)) + string(rune('0'+(tt.status%100)/10)) + string(rune('0'+tt.status%10))
			assert.Contains(t, output, statusStr)

			assert.Equal(t, tt.status, w.Code)
		})
	}
}

func TestGinLogger_WithQueryParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(GinLogger())

	router.GET("/search", func(c *gin.Context) {
		query := c.Query("q")
		c.JSON(http.StatusOK, gin.H{"query": query})
	})

	req := httptest.NewRequest("GET", "/search?q=test&page=1&sort=desc", nil)
	req.RemoteAddr = "192.168.1.100:8080"

	w := httptest.NewRecorder()

	output := captureStdout(func() {
		router.ServeHTTP(w, req)
	})

	// Проверяем, что путь выводится (query параметры НЕ показываются в Path)
	assert.Contains(t, output, "Path=/search")
	assert.Contains(t, output, "Method=GET")
	assert.Contains(t, output, "Статус ответа: 200")

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGinLogger_NextCalled(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	callOrder := []string{}

	router.Use(GinLogger())
	router.Use(func(c *gin.Context) {
		callOrder = append(callOrder, "middleware2")
		c.Next()
		callOrder = append(callOrder, "middleware2-after")
	})

	router.GET("/test", func(c *gin.Context) {
		callOrder = append(callOrder, "handler")
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Перехватываем вывод, но не проверяем его
	_ = captureStdout(func() {
		router.ServeHTTP(w, req)
	})

	// Проверяем порядок вызова
	expectedOrder := []string{"middleware2", "handler", "middleware2-after"}
	assert.Equal(t, expectedOrder, callOrder, "Middleware should call Next() properly")

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGinLogger_ConcurrentAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(GinLogger())

	router.GET("/concurrent", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"test": "concurrent"})
	})

	done := make(chan bool, 3)

	// Запускаем несколько горутин
	for i := 0; i < 3; i++ {
		go func(id int) {
			req := httptest.NewRequest("GET", "/concurrent", nil)
			req.RemoteAddr = "10.0.0." + string(rune('0'+id)) + ":8080"
			w := httptest.NewRecorder()

			// Не проверяем вывод, только отсутствие паники
			assert.NotPanics(t, func() {
				_ = captureStdout(func() {
					router.ServeHTTP(w, req)
				})
			})

			assert.Equal(t, http.StatusOK, w.Code)
			done <- true
		}(i)
	}

	// Ждем завершения всех горутин
	for i := 0; i < 3; i++ {
		<-done
	}
}

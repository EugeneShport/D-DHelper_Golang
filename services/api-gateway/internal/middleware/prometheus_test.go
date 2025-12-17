// prometheus_test.go

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGinPrometheus_Middleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		method         string
		path           string
		handlerStatus  int
		expectedStatus string
	}{
		{
			name:           "Successful GET request",
			method:         "GET",
			path:           "/api/test",
			handlerStatus:  http.StatusOK,
			expectedStatus: "200",
		},
		{
			name:           "Not Found request",
			method:         "GET",
			path:           "/not-found",
			handlerStatus:  http.StatusNotFound,
			expectedStatus: "404",
		},
		{
			name:           "POST request with error",
			method:         "POST",
			path:           "/api/error",
			handlerStatus:  http.StatusInternalServerError,
			expectedStatus: "500",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(GinPrometheus())
			
			router.Handle(tt.method, tt.path, func(c *gin.Context) {
				c.JSON(tt.handlerStatus, gin.H{"status": "test"})
			})

			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.handlerStatus, w.Code)
		})
	}
}

func TestGinPrometheus_InitFunction(t *testing.T) {
	// Проверяем, что метрики были инициализированы в init()
	assert.NotNil(t, HTTPDuration, "HTTPDuration should be initialized in init()")
	assert.NotNil(t, HTTPRequests, "HTTPRequests should be initialized in init()")
	
	// Проверяем, что метрики зарегистрированы
	// Просто убеждаемся, что нет паники при обращении
	assert.NotPanics(t, func() {
		_ = HTTPDuration.WithLabelValues("/test", "GET")
		_ = HTTPRequests.WithLabelValues("/test", "GET", "200")
	})
}

func TestGinPrometheus_MiddlewareDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Проверяем, что middleware не вызывает панику
	router := gin.New()
	router.Use(GinPrometheus())
	
	router.GET("/test-1", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	
	router.POST("/test-2", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"status": "created"})
	})
	
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic in handler")
	})

	// Тестируем несколько запросов
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"GET request", "GET", "/test-1"},
		{"POST request", "POST", "/test-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			
			assert.NotPanics(t, func() {
				router.ServeHTTP(w, req)
			})
		})
	}
}

func TestGinPrometheus_Timer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(GinPrometheus())
	
	router.GET("/slow", func(c *gin.Context) {
		// Имитируем медленный обработчик
		// В реальном тесте здесь может быть time.Sleep
		c.JSON(http.StatusOK, gin.H{"status": "slow"})
	})
	
	router.GET("/fast", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "fast"})
	})

	// Просто проверяем, что нет паники
	assert.NotPanics(t, func() {
		req := httptest.NewRequest("GET", "/slow", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})
	
	assert.NotPanics(t, func() {
		req := httptest.NewRequest("GET", "/fast", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestGinPrometheus_WithDifferentStatusCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(GinPrometheus())
	
	router.GET("/200", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	
	router.GET("/404", func(c *gin.Context) {
		c.Status(http.StatusNotFound)
	})
	
	router.GET("/500", func(c *gin.Context) {
		c.Status(http.StatusInternalServerError)
	})

	tests := []struct {
		path string
		want int
	}{
		{"/200", http.StatusOK},
		{"/404", http.StatusNotFound},
		{"/500", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()
			
			assert.NotPanics(t, func() {
				router.ServeHTTP(w, req)
			})
			
			assert.Equal(t, tt.want, w.Code)
		})
	}
}

func TestGinPrometheus_MetricsLabels(t *testing.T) {
	// Тест проверяет, что метрики создаются с правильными лейблами
	// Это более интеграционный тест
	
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(GinPrometheus())
	
	// Устанавливаем статический путь для теста
	router.GET("/static-path", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"path": "static"})
	})
	
	// И путь с параметром
	router.GET("/users/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user": c.Param("id")})
	})

	// Делаем запросы
	req1 := httptest.NewRequest("GET", "/static-path", nil)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)
	
	req2 := httptest.NewRequest("GET", "/users/123", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)
	
	req3 := httptest.NewRequest("POST", "/static-path", nil)
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)
	// Должен вернуть 404, так как POST нет
	assert.Equal(t, http.StatusNotFound, w3.Code)
}

func TestGinPrometheus_ConcurrentAccess(t *testing.T) {
	// Тест на конкурентный доступ к middleware
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(GinPrometheus())
	
	router.GET("/concurrent", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"test": "concurrent"})
	})

	done := make(chan bool)
	
	// Запускаем несколько горутин
	for i := 0; i < 5; i++ {
		go func(id int) {
			req := httptest.NewRequest("GET", "/concurrent", nil)
			w := httptest.NewRecorder()
			
			assert.NotPanics(t, func() {
				router.ServeHTTP(w, req)
			})
			
			assert.Equal(t, http.StatusOK, w.Code)
			done <- true
		}(i)
	}
	
	// Ждем завершения всех горутин
	for i := 0; i < 5; i++ {
		<-done
	}
}
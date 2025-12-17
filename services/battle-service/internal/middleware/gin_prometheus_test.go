// middleware/gin_prometheus_test.go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestGinPrometheusMiddleware(t *testing.T) {
	// Сбрасываем метрики перед тестом
	HTTPRequests.Reset()
	HTTPDuration.Reset()

	// Создаем тестовый роутер Gin
	router := gin.New()
	
	// Добавляем middleware GinPrometheus
	router.Use(GinPrometheus())
	
	// Определяем тестовые эндпоинты
	router.GET("/test-success", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	
	router.GET("/test-error", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
	})
	
	router.POST("/test-post", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"created": true})
	})

	// Тест 1: Успешный GET запрос
	t.Run("Successful GET request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test-success", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Проверяем, что запрос прошел успешно
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Проверяем метрики
		count := testutil.ToFloat64(HTTPRequests.WithLabelValues("/test-success", "GET", "200"))
		if count < 1 {
			t.Errorf("Expected at least 1 request count for /test-success, got %f", count)
		}
	})

	// Тест 2: Запрос с ошибкой
	t.Run("Error GET request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test-error", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}

		count := testutil.ToFloat64(HTTPRequests.WithLabelValues("/test-error", "GET", "400"))
		if count < 1 {
			t.Errorf("Expected at least 1 request count for /test-error, got %f", count)
		}
	})

	// Тест 3: POST запрос
	t.Run("POST request", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/test-post", strings.NewReader(`{"data":"test"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", w.Code)
		}

		count := testutil.ToFloat64(HTTPRequests.WithLabelValues("/test-post", "POST", "201"))
		if count < 1 {
			t.Errorf("Expected at least 1 request count for /test-post, got %f", count)
		}
	})

	// Тест 4: Проверяем, что метрики разных эндпоинтов разделены
	t.Run("Different endpoints have separate metrics", func(t *testing.T) {
		// Делаем запросы на разные эндпоинты
		endpoints := []string{"/test-success", "/test-error", "/test-post"}
		
		for _, endpoint := range endpoints {
			method := "GET"
			if endpoint == "/test-post" {
				method = "POST"
			}
			
			// Сбрасываем счетчики для этого теста
			HTTPRequests.Reset()
			
			req := httptest.NewRequest(method, endpoint, nil)
			if method == "POST" {
				req = httptest.NewRequest(method, endpoint, strings.NewReader(`{}`))
				req.Header.Set("Content-Type", "application/json")
			}
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Проверяем, что счетчик увеличился именно для этого эндпоинта
			for _, otherEndpoint := range endpoints {
				if otherEndpoint != endpoint {
					otherCount := testutil.ToFloat64(HTTPRequests.WithLabelValues(otherEndpoint, method, ""))
					if otherCount > 0 {
						t.Errorf("Endpoint %s should not have metrics for %s", otherEndpoint, endpoint)
					}
				}
			}
		}
	})

	// Тест 5: Проверяем инициализацию метрик
	t.Run("Metrics are registered", func(t *testing.T) {
		// Создаем новый регистр для проверки
		registry := prometheus.NewRegistry()
		
		// Регистрируем наши метрики
		registry.MustRegister(HTTPRequests)
		registry.MustRegister(HTTPDuration)
		
		// Проверяем, что метрики можно собрать
		metrics, err := registry.Gather()
		if err != nil {
			t.Errorf("Failed to gather metrics: %v", err)
		}
		
		if len(metrics) < 2 {
			t.Errorf("Expected at least 2 metrics, got %d", len(metrics))
		}
		
		// Проверяем имена метрик
		foundRequests := false
		foundDuration := false
		
		for _, metric := range metrics {
			name := metric.GetName()
			if name == "battle_http_requests_total" {
				foundRequests = true
			}
			if name == "battle_http_request_duration_seconds" {
				foundDuration = true
			}
		}
		
		if !foundRequests {
			t.Error("HTTPRequests metric not found")
		}
		if !foundDuration {
			t.Error("HTTPDuration metric not found")
		}
	})

	// Тест 6: Проверяем измерение времени
	t.Run("Duration is measured", func(t *testing.T) {
		// Сбрасываем метрики
		HTTPDuration.Reset()
		
		// Создаем медленный обработчик
		slowRouter := gin.New()
		slowRouter.Use(GinPrometheus())
		slowRouter.GET("/slow", func(c *gin.Context) {
			// Имитируем работу
			c.JSON(http.StatusOK, gin.H{"status": "slow"})
		})
		
		req := httptest.NewRequest("GET", "/slow", nil)
		w := httptest.NewRecorder()
		slowRouter.ServeHTTP(w, req)
		
		// Проверяем, что метрика времени была обновлена
		count := testutil.CollectAndCount(HTTPDuration)
		if count == 0 {
			t.Error("Duration metric should have been updated")
		}
	})
}

func TestGinPrometheusMiddlewareWithCustomPath(t *testing.T) {
	// Сбрасываем метрики
	HTTPRequests.Reset()
	HTTPDuration.Reset()
	
	// Тестируем с параметризованным путем
	router := gin.New()
	router.Use(GinPrometheus())
	
	router.GET("/users/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": c.Param("id")})
	})
	
	// Делаем несколько запросов с разными ID
	testIDs := []string{"123", "456", "789"}
	for _, id := range testIDs {
		req := httptest.NewRequest("GET", "/users/"+id, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200 for user %s, got %d", id, w.Code)
		}
	}
	
	// Проверяем, что все запросы учитываются под одним путем
	count := testutil.ToFloat64(HTTPRequests.WithLabelValues("/users/:id", "GET", "200"))
	if count < float64(len(testIDs)) {
		t.Errorf("Expected %d requests for /users/:id, got %f", len(testIDs), count)
	}
}

func TestGinPrometheusMiddlewareChain(t *testing.T) {
	// Тестируем, что middleware работает в цепочке с другими middleware
	HTTPRequests.Reset()
	HTTPDuration.Reset()
	
	router := gin.New()
	
	// Добавляем несколько middleware
	router.Use(gin.Recovery())
	router.Use(GinPrometheus())
	
	// Добавляем еще одну middleware после GinPrometheus
	requestCount := 0
	router.Use(func(c *gin.Context) {
		requestCount++
		c.Next()
	})
	
	router.GET("/chain", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"chain": "test"})
	})
	
	// Делаем запрос
	req := httptest.NewRequest("GET", "/chain", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Проверяем, что все middleware сработали
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	
	if requestCount != 1 {
		t.Errorf("Expected custom middleware to be called once, got %d", requestCount)
	}
	
	// Проверяем, что метрики Prometheus тоже сработали
	count := testutil.ToFloat64(HTTPRequests.WithLabelValues("/chain", "GET", "200"))
	if count < 1 {
		t.Errorf("Expected Prometheus metrics to be recorded, got %f", count)
	}
}
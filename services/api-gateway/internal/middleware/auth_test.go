// auth_test.go - исправленная версия

package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService для тестирования
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) GetUserFromRequest(ctx context.Context, r *http.Request) (string, bool) {
	args := m.Called(ctx, r)
	return args.String(0), args.Bool(1)
}

func (m *MockAuthService) GetUserIDBySession(ctx context.Context, sessionID string) (string, error) {
	args := m.Called(ctx, sessionID)
	return args.String(0), args.Error(1)
}

func TestGinAuth_Middleware_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		setupMock      func(*MockAuthService, *http.Request)
		expectedStatus int
		expectUserID   bool
		userIDValue    string
	}{
		{
			name: "Successful authentication",
			setupMock: func(mockAuth *MockAuthService, req *http.Request) {
				mockAuth.On("GetUserFromRequest", mock.Anything, req).
					Return("user-123", true)
			},
			expectedStatus: http.StatusOK,
			expectUserID:   true,
			userIDValue:    "user-123",
		},
		{
			name: "Failed authentication - no user",
			setupMock: func(mockAuth *MockAuthService, req *http.Request) {
				mockAuth.On("GetUserFromRequest", mock.Anything, req).
					Return("", false)
			},
			expectedStatus: http.StatusUnauthorized,
			expectUserID:   false,
		},
		{
			name: "Failed authentication - empty user ID",
			setupMock: func(mockAuth *MockAuthService, req *http.Request) {
				mockAuth.On("GetUserFromRequest", mock.Anything, req).
					Return("", true) // true но пустой userID
			},
			expectedStatus: http.StatusUnauthorized,
			expectUserID:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAuth := new(MockAuthService)
			router := gin.New()

			req := httptest.NewRequest("GET", "/protected", nil)
			tt.setupMock(mockAuth, req)

			// Создаем middleware с моком
			authMiddleware := func(c *gin.Context) {
				userID, ok := mockAuth.GetUserFromRequest(c.Request.Context(), c.Request)
				if !ok || userID == "" {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
					return
				}
				c.Set("user_id", userID)
				c.Request.Header.Set("X-User-ID", userID)
				c.Next()
			}

			router.Use(authMiddleware)

			var handlerUserID string
			var headerUserID string

			router.GET("/protected", func(c *gin.Context) {
				// ИСПРАВЛЕНО: c.Get() возвращает (any, bool)
				if userIDValue, exists := c.Get("user_id"); exists {
					handlerUserID = userIDValue.(string)
				}
				headerUserID = c.Request.Header.Get("X-User-ID")
				c.JSON(http.StatusOK, gin.H{"status": "authorized"})
			})

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectUserID {
				assert.Equal(t, tt.userIDValue, handlerUserID)
				assert.Equal(t, tt.userIDValue, headerUserID)
			} else {
				assert.Empty(t, handlerUserID)
				assert.Empty(t, headerUserID)
			}

			mockAuth.AssertExpectations(t)
		})
	}
}

func TestGinAuth_ContextPropagation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	// Middleware 1: Auth
	router.Use(func(c *gin.Context) {
		// Симулируем аутентификацию
		authHeader := c.GetHeader("X-Auth-Token")
		if authHeader == "valid-token" {
			c.Set("user_id", "user-from-token")
			c.Request.Header.Set("X-User-ID", "user-from-token")
			c.Next()
		} else {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
	})

	// Middleware 2: Логирование (использует user_id из контекста)
	router.Use(func(c *gin.Context) {
		if userID, exists := c.Get("user_id"); exists {
			c.Set("logged_user", userID.(string)+"-logged")
		}
		c.Next()
	})

	router.GET("/test", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		loggedUser, _ := c.Get("logged_user")
		headerUserID := c.Request.Header.Get("X-User-ID")

		c.JSON(http.StatusOK, gin.H{
			"user_id":     userID,
			"logged_user": loggedUser,
			"header_user": headerUserID,
		})
	})

	t.Run("With valid auth token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Auth-Token", "valid-token")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "user-from-token")
		assert.Contains(t, w.Body.String(), "user-from-token-logged")
	})

	t.Run("Without auth token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestGinAuth_AbortBehavior(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	callOrder := []string{}

	router.Use(func(c *gin.Context) {
		callOrder = append(callOrder, "auth-start")
		// Всегда abort
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		callOrder = append(callOrder, "auth-after-abort")
	})

	router.Use(func(c *gin.Context) {
		callOrder = append(callOrder, "should-not-be-called")
		c.Next()
	})

	router.GET("/test", func(c *gin.Context) {
		callOrder = append(callOrder, "handler-should-not-be-called")
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "forbidden")

	// Проверяем, что последующие middleware и handler не вызывались
	expectedOrder := []string{"auth-start", "auth-after-abort"}
	assert.Equal(t, expectedOrder, callOrder)
}

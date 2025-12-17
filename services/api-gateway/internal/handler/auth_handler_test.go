package handler

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"api-gateway/internal/service"
	"api-gateway/internal/storage"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func setupTestEnvironment(t *testing.T) (*gin.Engine, *AuthHandler, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)

	// Создаем реальные сервисы с тестовой БД
	userStorage := storage.NewUserStorage(db)
	sessionStorage := storage.NewSessionStorage(db)

	userService := service.NewUserService(userStorage)
	authService := service.NewAuthService(sessionStorage)

	// Создаем хендлер
	handler := NewAuthHandler(userService, authService)

	// Настраиваем роутер
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/v1/register", handler.Register)
	router.POST("/v1/login", handler.Login)
	router.POST("/v1/logout", handler.Logout)
	router.GET("/v1/auth/validate", handler.ValidateSession)
	router.GET("/v1/profile", handler.Profile)

	cleanup := func() {
		db.Close()
	}

	return router, handler, mock, cleanup
}

func TestAuthHandler_Register_Success(t *testing.T) {
	router, _, mock, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Настраиваем ожидание создания пользователя
	mock.ExpectExec("INSERT INTO users").
		WithArgs(sqlmock.AnyArg(), "testuser", sqlmock.AnyArg(), "test@example.com", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// JSON запрос
	reqBody := `{"username":"testuser","password":"password123","email":"test@example.com"}`
	req := httptest.NewRequest("POST", "/v1/register", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthHandler_Login_Success(t *testing.T) {
	router, _, mock, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Настраиваем поиск пользователя
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	rows := sqlmock.NewRows([]string{"id", "username", "password", "email", "created_at", "updated_at"}).
		AddRow("user-123", "testuser", string(hashedPassword), "test@example.com", time.Now(), time.Now())

	mock.ExpectQuery("SELECT id, username, password, email, created_at, updated_at FROM users WHERE username =").
		WithArgs("testuser").
		WillReturnRows(rows)

	// Настраиваем создание сессии
	mock.ExpectExec("INSERT INTO sessions").
		WithArgs(sqlmock.AnyArg(), "user-123", "", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// JSON запрос
	reqBody := `{"username":"testuser","password":"password123"}`
	req := httptest.NewRequest("POST", "/v1/login", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.1:12345"

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "login success")

	// Проверяем, что cookie установлена
	cookies := w.Result().Cookies()
	assert.Greater(t, len(cookies), 0)

	var sessionCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == "session_id" {
			sessionCookie = cookie
			break
		}
	}
	assert.NotNil(t, sessionCookie)
	assert.NotEmpty(t, sessionCookie.Value)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthHandler_Logout(t *testing.T) {
	router, _, mock, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Настраиваем удаление сессии
	mock.ExpectExec("DELETE FROM sessions WHERE session_id =").
		WithArgs("test-session").
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Создаем запрос с cookie
	req := httptest.NewRequest("POST", "/v1/logout", nil)
	req.AddCookie(&http.Cookie{
		Name:  "session_id",
		Value: "test-session",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверяем редирект
	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "/pages/login.html", w.Header().Get("Location"))

	// Проверяем, что cookie очищена
	cookies := w.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == "session_id" {
			sessionCookie = cookie
			break
		}
	}
	assert.NotNil(t, sessionCookie)
	assert.Equal(t, "", sessionCookie.Value)
	assert.True(t, sessionCookie.MaxAge < 0)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthHandler_ValidateSession_NoCookie(t *testing.T) {
	router, _, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Запрос без cookie
	req := httptest.NewRequest("GET", "/v1/auth/validate", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "no session")
}

func TestAuthHandler_ValidateSession_InvalidSession(t *testing.T) {
	router, _, mock, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Сессия не найдена
	mock.ExpectQuery("SELECT user_id FROM sessions WHERE session_id=\\$1 AND expires_at > NOW\\(\\) LIMIT 1").
		WithArgs("invalid-session").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest("GET", "/v1/auth/validate", nil)
	req.AddCookie(&http.Cookie{
		Name:  "session_id",
		Value: "invalid-session",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired session")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthHandler_Profile_NoCookie(t *testing.T) {
	router, _, _, cleanup := setupTestEnvironment(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/v1/profile", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Должен быть редирект на страницу логина
	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "/pages/login.html", w.Header().Get("Location"))
}

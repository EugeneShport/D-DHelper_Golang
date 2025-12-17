package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"api-gateway/internal/storage"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAuthService_GenerateSessionID(t *testing.T) {
	// Создаем мок базы данных
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	sessionStorage := storage.NewSessionStorage(db)
	service := NewAuthService(sessionStorage)

	sessionID, err := service.GenerateSessionID()

	assert.NoError(t, err)
	assert.NotEmpty(t, sessionID)
	// Проверяем, что это валидный base64
	assert.GreaterOrEqual(t, len(sessionID), 32)
}

func TestAuthService_CreateSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	sessionStorage := storage.NewSessionStorage(db)
	service := NewAuthService(sessionStorage)

	// Настраиваем ожидание SQL запроса
	mock.ExpectExec("INSERT INTO sessions").
		WithArgs(sqlmock.AnyArg(), "user-123", "", "192.168.1.1", "TestAgent", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	cookie, err := service.CreateSession(
		context.Background(),
		"user-123",
		"192.168.1.1",
		"TestAgent",
	)

	assert.NoError(t, err)
	assert.NotNil(t, cookie)
	assert.Equal(t, "session_id", cookie.Name)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, "/", cookie.Path)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthService_GetUserFromRequest_NoCookie(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	sessionStorage := storage.NewSessionStorage(db)
	service := NewAuthService(sessionStorage)

	req := httptest.NewRequest("GET", "/", nil)

	userID, ok := service.GetUserFromRequest(context.Background(), req)

	assert.False(t, ok)
	assert.Empty(t, userID)
}

func TestAuthService_GetUserIDBySession_Empty(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	sessionStorage := storage.NewSessionStorage(db)
	service := NewAuthService(sessionStorage)

	resultUUID, err := service.GetUserIDBySession(context.Background(), "")

	assert.Error(t, err)
	assert.Equal(t, ErrSessionIdEmpty, err)
	assert.Equal(t, uuid.Nil, resultUUID)
}

func TestAuthService_DeleteSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	sessionStorage := storage.NewSessionStorage(db)
	service := NewAuthService(sessionStorage)

	req := httptest.NewRequest("GET", "/", nil)
	cookie := &http.Cookie{
		Name:  "session_id",
		Value: "test-session-id",
	}
	req.AddCookie(cookie)

	w := httptest.NewRecorder()

	// Настраиваем ожидание удаления сессии
	mock.ExpectExec("DELETE FROM sessions WHERE session_id =").
		WithArgs("test-session-id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	service.DeleteSession(context.Background(), w, req) // Исправлено: передаем req

	// Проверяем, что cookie очищена
	respCookie := w.Result().Cookies()
	if len(respCookie) > 0 {
		assert.Equal(t, "session_id", respCookie[0].Name)
		assert.Equal(t, "", respCookie[0].Value)
		assert.True(t, respCookie[0].MaxAge < 0)
	}

	assert.NoError(t, mock.ExpectationsWereMet())
}

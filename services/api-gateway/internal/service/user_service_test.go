package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"api-gateway/internal/storage"
	"api-gateway/pkg/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestUserService_Authenticate_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)

	rows := sqlmock.NewRows([]string{"id", "username", "password", "email", "created_at", "updated_at"}).
		AddRow("user-123", "testuser", string(hashedPassword), "test@example.com", time.Now(), time.Now())

	mock.ExpectQuery("SELECT id, username, password, email, created_at, updated_at FROM users WHERE username =").
		WithArgs("testuser").
		WillReturnRows(rows)

	userID, err := service.Authenticate(context.Background(), "testuser", "correctpassword")

	assert.NoError(t, err)
	assert.Equal(t, "user-123", userID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserService_Authenticate_UserNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	mock.ExpectQuery("SELECT id, username, password, email, created_at, updated_at FROM users WHERE username =").
		WithArgs("nonexistent").
		WillReturnError(sql.ErrNoRows)

	userID, err := service.Authenticate(context.Background(), "nonexistent", "password")

	assert.Error(t, err)
	assert.Equal(t, ErrUserNotFound, err)
	assert.Empty(t, userID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserService_GetUserByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	rows := sqlmock.NewRows([]string{"id", "username", "password", "email", "created_at", "updated_at"}).
		AddRow("user-123", "testuser", "hashedpass", "test@example.com", time.Now(), time.Now())

	mock.ExpectQuery("SELECT id, username, password, email, created_at, updated_at FROM users WHERE id =").
		WithArgs("user-123").
		WillReturnRows(rows)

	user, err := service.GetUserByID(context.Background(), "user-123")

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "", user.Password) // пароль должен быть очищен
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserService_CheckPassword_Correct(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	user := &models.User{
		ID:       "user-123",
		Username: "testuser",
		Password: string(hashedPassword),
	}

	result := service.CheckPassword(user, "correctpassword")
	assert.True(t, result)
}

func TestUserService_CheckPassword_Wrong(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	user := &models.User{
		ID:       "user-123",
		Username: "testuser",
		Password: string(hashedPassword),
	}

	result := service.CheckPassword(user, "wrongpassword")
	assert.False(t, result)
}

func TestUserService_CheckPassword_NilUser(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	result := service.CheckPassword(nil, "password")
	assert.False(t, result)
}

func TestUserService_CheckPassword_EmptyPassword(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	userStorage := storage.NewUserStorage(db)
	service := NewUserService(userStorage)

	user := &models.User{
		ID:       "user-123",
		Username: "testuser",
		Password: "",
	}

	result := service.CheckPassword(user, "password")
	assert.False(t, result)
}

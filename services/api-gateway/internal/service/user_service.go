package service

import (
	"context"
	"errors"

	"api-gateway/internal/storage"
	"api-gateway/pkg/models"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
	ErrSessionIdEmpty  = errors.New("session id empty")
)

type UserService struct {
	Users *storage.UserStorage
}

func NewUserService(users *storage.UserStorage) *UserService {
	return &UserService{Users: users}
}

// Регистрация нового пользователя
func (s *UserService) RegisterUser(ctx context.Context, username, password, email string) (*models.User, error) {

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: username,
		Password: string(hashed),
		Email:    email,
	}

	err = s.Users.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	user.Password = ""
	return user, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user, err := s.Users.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	user.Password = ""
	return user, nil
}

// GetUserByUsername возвращает пользователя по username
func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user, err := s.Users.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	user.Password = ""
	return user, nil
}

// UpdateUser обновляет пользователя, включая возможность смены пароля
func (s *UserService) UpdateUser(ctx context.Context, id, username, password, email string) (*models.User, error) {
	user, err := s.Users.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	user.Username = username
	user.Email = email
	if password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashed)
	}

	if err := s.Users.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	user.Password = ""
	return user, nil
}

// DeleteUser удаляет пользователя по ID
func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	user, err := s.Users.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	return s.Users.DeleteUser(ctx, id)
}

// ListUsers возвращает список пользователей с лимитом и оффсетом
func (s *UserService) ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error) {
	users, err := s.Users.ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		u.Password = ""
	}
	return users, nil
}

// Authenticate проверяет username и пароль (для логина)
func (s *UserService) Authenticate(ctx context.Context, username, password string) (string, error) {
	user, err := s.Users.GetUserByUsername(ctx, username)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidPassword
	}

	return user.ID, nil
}

func (s *UserService) CheckPassword(user *models.User, password string) bool {
	if user == nil || user.Password == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}

package service

import (
	"api-gateway/internal/storage"
	"api-gateway/pkg/models"
	"context"
	"golang.org/x/crypto/bcrypt"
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

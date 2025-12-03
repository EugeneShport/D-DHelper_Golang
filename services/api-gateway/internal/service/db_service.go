package service

import (
	"api-gateway/internal/storage"
	"database/sql"
	"fmt"
)

type DBService struct {
	DB *sql.DB
}

func NewDBService(dsn string) (*DBService, error) {
	db, err := storage.ConnectPostgres(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect db: %w", err)
	}
	return &DBService{DB: db}, nil
}

func (s *DBService) Close() error {
	return s.DB.Close()
}

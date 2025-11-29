package service

import "database/sql"

type GatewayService struct {
	DB *sql.DB
}

func NewGatewayService(db *sql.DB) *GatewayService {
	return &GatewayService{DB: db}
}

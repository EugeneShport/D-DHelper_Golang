package service

import "database/sql"

type SheetService struct {
	DB *sql.DB
}

func NewSheetService(db *sql.DB) *SheetService {
	return &SheetService{DB: db}
}

package service

import (
	"database/sql"

	"github.com/redis/go-redis/v9"
)

type BattleService struct {
	DB  *sql.DB
	RDB *redis.Client
}

func NewBattleService(db *sql.DB, rdb *redis.Client) *BattleService {
	return &BattleService{DB: db, RDB: rdb}
}

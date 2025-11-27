package database

import (
	"database/sql"
	"log"
)

var DB *sql.DB

func createUsersTable() {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL
		);
	`)
	if err != nil {
		log.Fatal("createUsersTable:", err)
	}
}

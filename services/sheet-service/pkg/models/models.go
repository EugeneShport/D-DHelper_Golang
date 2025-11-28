package models

import "time"

type Monster struct {
	ID    string `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	MaxHP int    `json:"maxHP" db:"max_hp"`
	AC    int    `json:"ac" db:"ac"`

	Str        int `json:"str" db:"str"`
	Dex        int `json:"dex" db:"dex"`
	Con        int `json:"con" db:"con"`
	Int        int `json:"int" db:"int"`
	Wis        int `json:"wis" db:"wis"`
	Cha        int `json:"cha" db:"cha"`
	Experience int `json:"experience" db:"experience"`

	Description string `json:"description" db:"description"`
	CreatedBy   string `json:"createdBy" db:"created_by"`

	Status string `json:"status" db:"status"`

	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

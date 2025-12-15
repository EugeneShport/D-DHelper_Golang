package dto

import (
	"battle-service/pkg/models"
	"time"

	"github.com/google/uuid"
)

type SceneTemplateDTO struct {
	ID           uuid.UUID                     `json:"id"`
	Name         string                        `json:"name"`
	Description  string                        `json:"description"`
	MaxPlayers   int                           `json:"maxPlayers"`
	AccessStatus models.AccessStatus           `json:"accessStatus"`
	CreatedBy    uuid.UUID                     `json:"createdBy"`
	CreatedAt    time.Time                     `json:"createdAt"`
	UpdatedAt    time.Time                     `json:"updatedAt"`
	Monsters     []models.SceneTemplateMonster `json:"monsters"`
}

// CreateSceneTemplateDTO — создание сцены
type CreateSceneTemplateDTO struct {
	Name         string              `json:"name" binding:"required"`
	Description  string              `json:"description"`
	MaxPlayers   int                 `json:"maxPlayers" binding:"required"`
	AccessStatus models.AccessStatus `json:"accessStatus"`
	Monsters     []struct {
		Name        string `json:"name"`
		MaxHP       int    `json:"maxHP"`
		AC          int    `json:"ac"`
		Str         int    `json:"str"`
		Dex         int    `json:"dex"`
		Con         int    `json:"con"`
		Int         int    `json:"int"`
		Wis         int    `json:"wis"`
		Cha         int    `json:"cha"`
		Experience  int    `json:"experience"`
		Description string `json:"description"`
	} `json:"monsters" binding:"required"`
}

// SceneTemplateUpdateDTO — обновление сцены
type SceneTemplateUpdateDTO struct {
	Name         *string              `json:"name"`
	Description  *string              `json:"description"`
	MaxPlayers   *int                 `json:"maxPlayers"`
	AccessStatus *models.AccessStatus `json:"accessStatus"`
}

// ActivateSceneDTO Активация сцены (создание Instance)
type ActivateSceneDTO struct {
	Players []PlayerInitDTO `json:"players"`
}

type PlayerInitDTO struct {
	Name string `json:"name"`
	HP   int    `json:"hp"`
	Note string `json:"note"`
}

// InitiativeDTO Ввод инициативы
type InitiativeDTO struct {
	Actors []struct {
		ID         string `json:"id"`
		Initiative int    `json:"initiative"`
	} `json:"actors"`
}

// UpdateActorDTO Обновление состояния актора
type UpdateActorDTO struct {
	ID     string              `json:"id"`
	HP     *int                `json:"hp"`
	Status *models.ActorStatus `json:"status"`
	Notes  *string             `json:"notes"`
}

// SceneTemplateListDTO — список сцен
type SceneTemplateListDTO struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	MaxPlayers    int       `json:"maxPlayers"`
	MonstersCount int       `json:"monstersCount"`
	Experience    int       `json:"experience"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

//     STD RESPONSES

type ErrorResponseDTO struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type SuccessResponseDTO struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type HealthResponseDTO struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
	Version  string `json:"version"`
}

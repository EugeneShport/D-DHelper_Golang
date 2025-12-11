package dto

import (
	"battle-service/pkg/models"
	"time"

	"github.com/google/uuid"
)

//      SCENE

type PlayerInputDTO struct {
	Name       string `json:"name"`
	Initiative int    `json:"initiative"`
}

// SceneCreateDTO — создание сцены
type SceneCreateDTO struct {
	Name         string              `json:"name" binding:"required"`
	Description  string              `json:"description"`
	Players      []PlayerInputDTO    `json:"players" binding:"required"`
	Monsters     []uuid.UUID         `json:"monsters" binding:"required"`
	AccessStatus models.AccessStatus `json:"accessStatus"`
}

// SceneUpdateDTO — обновление сцены
type SceneUpdateDTO struct {
	Name         *string              `json:"name"`
	Description  *string              `json:"description"`
	Status       *string              `json:"status"`
	AccessStatus *models.AccessStatus `json:"accessStatus"`
}

func (s SceneUpdateDTO) ToMap() map[string]interface{} {
	out := make(map[string]interface{})

	if s.Name != nil {
		out["name"] = *s.Name
	}
	if s.Description != nil {
		out["description"] = *s.Description
	}

	if s.Status != nil {
		out["status"] = *s.Status
	}

	if s.AccessStatus != nil {
		out["access_status"] = *s.AccessStatus
	}

	return out
}

// SceneResponseDTO — ответ API
type SceneResponseDTO struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	CurrentTurn   int       `json:"currentTurn"`
	RoundNumber   int       `json:"roundNumber"`
	PlayerCount   int       `json:"playerCount"`
	Experience    int       `json:"experience"`
	AccessStatus  string    `json:"accessStatus"`
	CreatedBy     uuid.UUID `json:"createdBy"`
	CreatedAt     int64     `json:"createdAt"`
	UpdatedAt     int64     `json:"updatedAt"`
	MonstersCount int       `json:"monstersCount"`
}

// SceneListDTO — список сцен
type SceneListDTO struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	PlayerCount   int       `json:"playerCount"`
	MonstersCount int       `json:"monstersCount"`
	Experience    int       `json:"experience"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

//     PARTICIPANTS

type ParticipantDTO struct {
	ID              uuid.UUID `json:"id"`
	SceneID         uuid.UUID `json:"sceneId"`
	Type            string    `json:"participantType"` // "monster" или "player"
	MonsterSheetID  *string   `json:"monsterSheetId"`
	PlayerName      *string   `json:"playerName"`
	CurrentHP       int       `json:"currentHP"`
	TemporaryHP     int       `json:"temporaryHP"`
	InitiativeOrder int       `json:"initiativeOrder"`
	StatusEffects   []string  `json:"statusEffects"`
	InitiativeMod   int       `json:"initiativeMod"`
	IsDead          bool      `json:"isDead"`
	Name            string    `json:"name"`
	AC              int       `json:"ac"`
}

//     BATTLE

type BattleStartDTO struct {
	PlayerInitiatives map[string]int `json:"playerInitiatives"`
}

type BattleResponseDTO struct {
	Scene            *SceneResponseDTO `json:"scene"`
	Participants     []*ParticipantDTO `json:"participants"`
	CurrentTurnIndex int               `json:"currentTurnIndex"`
}

// Next turn / HP update

type HPUpdateDTO struct {
	HP int `json:"hp" binding:"required,min=0"`
}

//      MONSTERS

// Данные приходят из sheet-service
type MonsterInfoDTO struct {
	ID          string `json:"id"`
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

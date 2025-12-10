package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

var rnd = rand.New(rand.NewSource(time.Now().UnixNano()))

type AccessStatus string

const (
	AccessStatusPublic  AccessStatus = "public"
	AccessStatusPrivate AccessStatus = "private"
)

type SceneStatus string

const (
	SceneStatusPreparing SceneStatus = "preparing"
	SceneStatusActive    SceneStatus = "active"
	SceneStatusPaused    SceneStatus = "paused"
	SceneStatusCompleted SceneStatus = "completed"
)

type ParticipantType string

const (
	ParticipantTypeMonster ParticipantType = "monster"
	ParticipantTypePlayer  ParticipantType = "player"
)

type Scene struct {
	ID               uuid.UUID    `json:"id" db:"id"`
	Name             string       `json:"name" db:"name"`
	Description      string       `json:"description" db:"description"`
	Status           SceneStatus  `json:"status" db:"status"`
	CurrentTurnIndex int          `json:"currentTurnIndex" db:"current_turn_index"`
	RoundNumber      int          `json:"roundNumber" db:"round_number"`
	PlayerCount      int          `json:"playerCount" db:"player_count"`
	Experience       int          `json:"experience" db:"experience"`
	AccessStatus     AccessStatus `json:"accessStatus" db:"access_status"`
	CreatedBy        uuid.UUID    `json:"createdBy" db:"created_by"`
	CreatedAt        time.Time    `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time    `json:"updatedAt" db:"updated_at"`
}

type SceneParticipant struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	SceneID         uuid.UUID       `json:"sceneId" db:"scene_id"`
	ParticipantType ParticipantType `json:"type" db:"participant_type"`

	// Monster
	MonsterSheetID *uuid.UUID `json:"monsterSheetId,omitempty" db:"monster_sheet_id"`

	// Player
	PlayerName string `json:"playerName" db:"player_name"`

	DamageTaken     int         `json:"damageTaken" db:"damage_taken"`
	TemporaryHP     int         `json:"temporaryHp" db:"temporary_hp"`
	InitiativeOrder int         `json:"initiativeOrder" db:"initiative_order"`
	InitiativeMod   int         `json:"initiativeMod" db:"initiative_mod"`
	StatusEffects   StringSlice `json:"statusEffects" db:"status_effects"`
}

type MonsterData struct {
	ID    uuid.UUID `json:"id" db:"id"`
	Name  string    `json:"name" db:"name"`
	MaxHP int       `json:"maxHP" db:"max_hp"`
	AC    int       `json:"ac" db:"ac"`

	Str int `json:"str" db:"str"`
	Dex int `json:"dex" db:"dex"`
	Con int `json:"con" db:"con"`
	Int int `json:"int" db:"int"`
	Wis int `json:"wis" db:"wis"`
	Cha int `json:"cha" db:"cha"`

	Experience  int    `json:"experience" db:"experience"`
	Description string `json:"description" db:"description"`
}

type BattleState struct {
	Scene            *Scene              `json:"scene"`
	Participants     []*SceneParticipant `json:"participants"`
	CurrentTurnIndex int                 `json:"currentTurnIndex"`
}

type StringSlice []string

/*
	func (s *StringSlice) Scan(value interface{}) error {
		if value == nil {
			*s = StringSlice{}
			return nil
		}

		switch v := value.(type) {
		case []byte:
			return json.Unmarshal(v, s)
		case string:
			return json.Unmarshal([]byte(v), s)
		default:
			return errors.New("unsupported type for StringSlice")
		}
	}
*/
func (s *StringSlice) Scan(src interface{}) error {
	if src == nil {
		*s = nil
		return nil
	}
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, s)
	case string:
		return json.Unmarshal([]byte(v), s)
	default:
		return errors.New("unsupported type for StringSlice")
	}
}

/*
	func (s *StringSlice) Value() (driver.Value, error) {
		if s == nil {
			return "[]", nil
		}
		return json.Marshal(s)
	}
*/
func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil // Пустой массив для nil
	}
	return json.Marshal(s) // Marshal []string в []byte
}

func CalculateInitiative(modifier int) int {
	return rnd.Intn(20) + 1 + modifier
}

func CalculateModifier(score int) int {
	return (score - 10) / 2
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

var rnd = rand.New(rand.NewSource(time.Now().UnixNano()))

type AccessStatus string

const (
	AccessPrivate AccessStatus = "private"
	AccessPublic  AccessStatus = "public"
)

type InstanceStatus string

const (
	InstanceActive   InstanceStatus = "active"
	InstancePaused   InstanceStatus = "paused"
	InstanceFinished InstanceStatus = "finished"
)

type ActorStatus string

const (
	ActorActive      ActorStatus = "active"
	ActorUnconscious ActorStatus = "unconscious"
	ActorDead        ActorStatus = "dead"
	ActorFleeing     ActorStatus = "fleeing"
	ActorStunned     ActorStatus = "stunned"
	ActorPoisoned    ActorStatus = "poisoned"
)

type JSONB map[string]interface{}

// -------------
// TEMPLATE -  Шаблон сцены
// -------------
type SceneTemplate struct {
	ID           uuid.UUID    `json:"id" db:"id"`
	Name         string       `json:"name" db:"name"`
	Description  string       `json:"description" db:"description"`
	MaxPlayers   int          `json:"maxPlayers" db:"max_players"`
	AccessStatus AccessStatus `json:"accessStatus" db:"access_status"`
	CreatedBy    uuid.UUID    `json:"createdBy" db:"created_by"`
	CreatedAt    time.Time    `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time    `json:"updatedAt" db:"updated_at"`
}

type SceneTemplateMonster struct {
	ID          uuid.UUID `db:"id"`
	TemplateID  uuid.UUID `db:"template_id"`
	Name        string    `json:"name" db:"name"`
	MaxHP       int       `json:"maxHP" db:"max_hp"`
	AC          int       `json:"ac" db:"ac"`
	Str         int       `json:"str" db:"str"`
	Dex         int       `json:"dex" db:"dex"`
	Con         int       `json:"con" db:"con"`
	Int         int       `json:"int" db:"int"`
	Wis         int       `json:"wis" db:"wis"`
	Cha         int       `json:"cha" db:"cha"`
	Experience  int       `json:"experience" db:"experience"`
	Description string    `json:"description" db:"description"`
	Count       int       `db:"count"` // Количество экземпляров при активации
}

// -----------
// INSTANCE - сцена боевая часть
// -----------
type SceneInstance struct {
	ID         uuid.UUID `json:"id"`
	TemplateID uuid.UUID `json:"template_id"`

	Players  []PlayerInstance  `json:"players"`
	Monsters []MonsterInstance `json:"monsters"`

	TurnOrder   []string `json:"turn_order"` // список actorID, сортировка по инициативе
	CurrentTurn int      `json:"current_turn"`
	RoundNumber int      `json:"round"`

	Status    InstanceStatus `json:"status"` // active, paused, finished
	CreatedBy uuid.UUID      `json:"сreated_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// -------
// INSTANCE - акторы
// -----------
type PlayerInstance struct {
	ID   string `json:"id"` // "player-uuid-random"
	Name string `json:"name"`

	Initiative int `json:"initiative"`
	HP         int `json:"hp"`

	Status ActorStatus `json:"status"` // active, unconscious, dead, fleeing, stunned...
	Notes  string      `json:"notes"`
}

type MonsterInstance struct {
	ID         string `json:"id"` // "monster-uuid-random"
	Name       string `json:"name"`
	MaxHP      int    `json:"max_hp"`
	CurrentHP  int    `json:"current_hp"`
	AC         int    `json:"ac"`
	Experience int    `json:"experience"`

	Initiative int         `json:"initiative"`
	Status     ActorStatus `json:"status"`
	Notes      string      `json:"notes"`
}

// -------------
// Результат боя
// --------------

type CombatResult struct {
	ID         uuid.UUID `db:"id"`
	InstanceID uuid.UUID `db:"instance_id"`
	TemplateID uuid.UUID `db:"template_id"`
	CreatedBy  uuid.UUID `db:"created_by"`

	Summary json.RawMessage `db:"summary"`
	Winner  string          `db:"winner"`

	CreatedAt time.Time `db:"created_at"`
}

type MonsterData struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	MaxHP       int       `json:"maxHP" db:"max_hp"`
	AC          int       `json:"ac" db:"ac"`
	Str         int       `json:"str" db:"str"`
	Dex         int       `json:"dex" db:"dex"`
	Con         int       `json:"con" db:"con"`
	Int         int       `json:"int" db:"int"`
	Wis         int       `json:"wis" db:"wis"`
	Cha         int       `json:"cha" db:"cha"`
	Experience  int       `json:"experience" db:"experience"`
	Description string    `json:"description" db:"description"`
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan JSONB")
	}

	return json.Unmarshal(bytes, j)
}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

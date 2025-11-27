package sheet

import (
	"time"

	"github.com/google/uuid"
)

type Sheet struct {
	ID        uuid.UUID              `json:"id"`
	OwnerID   uuid.UUID              `json:"owner_id"`
	Title     string                 `json:"title"` // Имя существа
	Type      string                 `json:"type"`  // Типы монстров или мобов, хз
	Data      map[string]interface{} `json:"data"`  // характеристики и особенности существа
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

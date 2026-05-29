package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type TimelineEntry struct {
	ID uuid.UUID `gorm:"primaryKey"`

	IncidentID uuid.UUID

	Type string // - state_change, note, attachment, update

	Author  string
	Message string

	Metadata datatypes.JSONMap `gorm:"type:jsonb;default:'{}'" json:"metadata"`

	CreatedAt time.Time
}

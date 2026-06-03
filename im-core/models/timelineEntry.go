package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type TimelineEntry struct {
	ID uuid.UUID `gorm:"primaryKey"`

	IncidentID uuid.UUID `gorm:"index;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`

	Type string // - state_change, note, attachment, update

	Author  string
	Title   string
	Message string

	Editable bool `gorm:"default:false"`

	Metadata datatypes.JSONMap `gorm:"type:jsonb;default:'{}'" json:"metadata"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

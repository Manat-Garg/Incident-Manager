package models

import (
	"time"

	"github.com/google/uuid"
)

type StateTiming struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"incident_id"`
	State           string     `gorm:"not null" json:"state"`
	EnteredAt       time.Time  `gorm:"not null" json:"entered_at"`
	ExitedAt        *time.Time `json:"exited_at,omitempty"`
	DurationSeconds *float64   `json:"duration_seconds,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

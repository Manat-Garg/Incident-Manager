package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ContextEvent struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	IncidentID uuid.UUID `gorm:"type:uuid;index"`

	Source    string
	SourceID  string
	EventType string

	OccurredAt time.Time
	Author     string

	ContentHash string
	Text        string

	Metadata datatypes.JSONMap `gorm:"type:jsonb"`

	IngestedAt time.Time
}

func (ContextEvent) TableName() string {
	return "incident_context_events"
}

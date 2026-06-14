package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Summary struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	IncidentID uuid.UUID `gorm:"type:uuid;index"`

	Version int
	Status  string

	SummaryJSON datatypes.JSONMap `gorm:"type:jsonb"`

	GeneratedAt time.Time
}

func (Summary) TableName() string {
	return "incident_summaries"
}

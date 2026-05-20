package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Bridge struct {
	ID         uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID uuid.UUID         `gorm:"type:uuid;not null" json:"incident_id"`
	Provider   string            `gorm:"not null" json:"provider"`
	ExternalID string            `gorm:"not null" json:"external_id"`
	URL        string            `json:"url"`
	Metadata   datatypes.JSONMap `gorm:"type:jsonb;default:'{}'" json:"metadata"`
	CreatedAt  time.Time         `json:"created_at"`
}

func (Bridge) TableName() string {
	return "incident_bridges"
}

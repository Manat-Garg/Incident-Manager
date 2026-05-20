package models

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	IncidentID uuid.UUID `gorm:"type:uuid;not null;index" json:"incident_id"`

	PluginName  string `gorm:"not null;index" json:"plugin_name"`
	ExternalID  string `gorm:"not null" json:"external_id"` // e.g. JIRA-123
	ExternalURL string `gorm:"not null" json:"external_url"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

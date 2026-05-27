package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Incident struct {
	// Primary identity
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	DisplayID string `gorm:"uniqueIndex;" json:"display_id"`

	// Core fields
	Title       string `gorm:"not null" json:"title"`
	Description string `json:"description"`
	Severity    string `gorm:"not null" json:"severity"`

	// Workflow state
	CurrentState string `gorm:"not null" json:"current_state"`
	WorkflowName string `gorm:"not null" json:"workflow_name"`

	// Ownership
	Service string `gorm:"not null" json:"service"`
	Team    string `gorm:"not null" json:"team"`

	// External reference
	CustomerID *string `json:"customer_id"`

	// Extensible structured data
	// Includes:
	// - bridge { mode, bridge_id, name }
	// - important_urls []
	// - attachments []
	// - incident_commander
	Metadata datatypes.JSONMap `gorm:"type:jsonb;default:'{}'" json:"metadata"`

	// OnCallNotifiedAt marks when PagerDuty notification was successfully sent.
	OnCallNotifiedAt *time.Time `gorm:"index" json:"oncall_notified_at,omitempty"`

	// Audit
	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tickets []Ticket `gorm:"foreignKey:IncidentID" json:"tickets"`
}

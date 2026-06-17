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

	// - keep metadata ONLY for flexible data (NOT core features)
	Metadata datatypes.JSONMap `gorm:"type:jsonb;default:'{}'" json:"metadata"`

	// - NEW: state timings
	StateTimings datatypes.JSONMap `gorm:"type:jsonb;default:'{}'" json:"state_timings"`
	// OnCallNotifiedAt marks when PagerDuty notification was successfully sent.
	OnCallNotifiedAt *time.Time `gorm:"index" json:"oncall_notified_at,omitempty"`

	// Audit
	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tickets         []Ticket         `gorm:"foreignKey:IncidentID" json:"tickets"`
	Bridges         []Bridge         `gorm:"foreignKey:IncidentID" json:"bridges"`
	IntegrationJobs []IntegrationJob `gorm:"foreignKey:IncidentID" json:"integration_jobs"`
	ActionItems     []ActionItem     `gorm:"foreignKey:IncidentID" json:"action_items"`

	// - NEW relationships
	Attachments        []Attachment   `gorm:"foreignKey:IncidentID" json:"attachments"`
	ImportantURLs      []ImportantURL `gorm:"foreignKey:IncidentID" json:"important_urls"`
	StateTimingRecords []StateTiming  `gorm:"foreignKey:IncidentID" json:"state_timing_records"`
	Notes              []Note         `gorm:"foreignKey:IncidentID" json:"notes"`
	RCA                *RCA           `gorm:"foreignKey:IncidentID" json:"rca,omitempty"`

	Stakeholders []IncidentStakeholder `gorm:"foreignKey:IncidentID" json:"stakeholders,omitempty"`
}

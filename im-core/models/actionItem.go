package models

import (
	"time"

	"github.com/google/uuid"
)

// ActionItemStatus represents the lifecycle state of an action item.
type ActionItemStatus string

const (
	ActionItemOpen       ActionItemStatus = "open"
	ActionItemInProgress ActionItemStatus = "in_progress"
	ActionItemDone       ActionItemStatus = "done"
	ActionItemCancelled  ActionItemStatus = "cancelled"
)

// ActionItem is a first-class child entity of Incident.
// Each action item belongs to exactly one incident.
type ActionItem struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	IncidentID uuid.UUID `gorm:"type:uuid;not null;index" json:"incident_id"`

	Title       string `gorm:"not null" json:"title"`
	Description string `json:"description"`
	Assignee    string `json:"assignee"`
	Status      string `gorm:"not null;default:open" json:"status"`

	DueDate *time.Time `json:"due_date,omitempty"`

	// Jira external ticket reference (populated when Jira integration creates a subtask)
	ExternalTicketID  *string `json:"external_ticket_id,omitempty"`
	ExternalTicketURL *string `json:"external_ticket_url,omitempty"`

	// Audit
	CreatedBy uuid.UUID `gorm:"type:uuid" json:"created_by"`
	UpdatedBy uuid.UUID `gorm:"type:uuid" json:"updated_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

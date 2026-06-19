package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// RCAStatus represents the lifecycle state of an RCA.
type RCAStatus string

const (
	RCAStatusDraft    RCAStatus = "draft"
	RCAStatusApproved RCAStatus = "approved"
)

// RCA is a first-class child entity of Incident.
// Each incident has exactly one RCA (or zero, which is treated as a draft).
type RCA struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	IncidentID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"incident_id"`

	// Content stores the RCA body as a JSON object (summary, description, etc.).
	Content datatypes.JSONMap `gorm:"type:jsonb" json:"content"`

	// Status is either "draft" or "approved".
	Status string `gorm:"not null;default:draft" json:"status"`

	// ApprovedBy is the email or identifier of the user who approved the RCA.
	ApprovedBy string `json:"approved_by"`

	// ApprovedByName is the display name of the approver (e.g. "Manat Garg"),
	// shown in the UI. ApprovedBy keeps the email for downstream use (Jira, etc.).
	ApprovedByName string `json:"approved_by_name"`

	// ApprovedAt is the timestamp when the RCA was approved.
	ApprovedAt *time.Time `json:"approved_at,omitempty"`

	// JiraCommentPostedAt records when the approved-RCA comment was posted to
	// Jira. The integration job queue is at-least-once, so this marker lets the
	// handler skip re-posting if a retry occurs after the comment already went
	// out (e.g. the job-status commit failed post-publish).
	JiraCommentPostedAt *time.Time `json:"jira_comment_posted_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsApproved returns true if the RCA status is approved.
func (r *RCA) IsApproved() bool {
	return r.Status == string(RCAStatusApproved)
}

// ContentSummary returns the summary field from the content JSON, if present.
func (r *RCA) ContentSummary() string {
	if r.Content == nil {
		return ""
	}
	if s, ok := r.Content["summary"].(string); ok {
		return s
	}
	return ""
}

// ContentDescription returns the description field from the content JSON, if present.
func (r *RCA) ContentDescription() string {
	if r.Content == nil {
		return ""
	}
	if s, ok := r.Content["description"].(string); ok {
		return s
	}
	return ""
}

// HasContent returns true if the RCA has any non-empty content.
func (r *RCA) HasContent() bool {
	return r.ContentSummary() != "" || r.ContentDescription() != ""
}

// TableName returns the database table name for RCA.
func (RCA) TableName() string {
	return "rcas"
}

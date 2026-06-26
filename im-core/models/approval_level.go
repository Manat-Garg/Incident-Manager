package models

import (
	"time"

	"github.com/google/uuid"
)

// ApprovalLevel is an ordered stage in an incident's hierarchical RCA approval
// chain. Levels are created before the incident closes; each level groups a set
// of owners (IncidentStakeholder rows whose Level matches LevelOrder), and any
// one owner of the level may approve it. Level N (the highest LevelOrder) is the
// final authority — its approval gates incident closure.
type ApprovalLevel struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_incident_level" json:"incident_id"`
	// LevelOrder is 1-based and unique per incident (1 = first/lowest level).
	LevelOrder int       `gorm:"not null;uniqueIndex:idx_incident_level" json:"level_order"`
	CreatedBy  string    `gorm:"not null" json:"created_by"`
	CreatedAt  time.Time `gorm:"not null" json:"created_at"`
}

func (ApprovalLevel) TableName() string {
	return "approval_levels"
}

// RCALevelApproval records a single level's approval of the RCA: which level,
// who approved (one owner per level), and whether the RCA had been edited since
// the previous comment (which controls the Jira comment heading). There is at
// most one row per (incident, level); edit-resets delete rows from the edited
// level upward.
type RCALevelApproval struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_incident_approval_level" json:"incident_id"`
	Level          int       `gorm:"not null;uniqueIndex:idx_incident_approval_level" json:"level"`
	ApprovedBy     string    `gorm:"not null" json:"approved_by"`
	ApprovedByName string    `json:"approved_by_name"`
	ApprovedAt     time.Time `gorm:"not null" json:"approved_at"`
	// WasEdited marks that this approval was of an edited RCA (drives the
	// "Edited RCA" Jira comment heading instead of the plain approver note).
	WasEdited       bool       `gorm:"default:false" json:"was_edited"`
	CommentPostedAt *time.Time `json:"comment_posted_at,omitempty"`
}

func (RCALevelApproval) TableName() string {
	return "rca_level_approvals"
}

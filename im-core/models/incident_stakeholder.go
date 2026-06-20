package models

import (
	"time"

	"github.com/google/uuid"
)

type IncidentStakeholder struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID  uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_incident_user" json:"incident_id"`
	UserID      string    `gorm:"not null;uniqueIndex:idx_incident_user" json:"user_id"`
	DisplayName string    `gorm:"not null" json:"display_name"`
	Email       string    `gorm:"default:''" json:"email"`
	// Level is the approval level this owner belongs to (1-based). Owners are
	// unique to a single level. Existing rows default to level 1.
	Level   int       `gorm:"not null;default:1" json:"level"`
	AddedBy string    `gorm:"not null" json:"added_by"`
	AddedAt time.Time `gorm:"not null" json:"added_at"`
}

func (IncidentStakeholder) TableName() string {
	return "incident_stakeholders"
}

package models

import (
	"time"

	"github.com/google/uuid"
)

// SummaryCursor stores the last processed context event for incremental summary generation.
type SummaryCursor struct {
	IncidentID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	LastEventID        uuid.UUID `gorm:"type:uuid;index"`
	LastOccurredAt     time.Time
	LastSummaryVersion int
	UpdatedAt          time.Time
}

func (SummaryCursor) TableName() string {
	return "incident_summary_cursors"
}

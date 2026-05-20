package models

import (
	"time"

	"github.com/google/uuid"
)

type TimelineEntry struct {
	ID uuid.UUID `gorm:"primaryKey"`

	IncidentID uuid.UUID
	Author     string
	Message    string

	CreatedAt time.Time
}

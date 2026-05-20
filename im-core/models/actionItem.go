package models

import (
	"time"

	"github.com/google/uuid"
)

type ActionItem struct {
	ID uuid.UUID `gorm:"primaryKey"`

	IncidentID  uuid.UUID
	Title       string
	Description string
	Owner       string
	Status      string

	// External reference (optional)
	ExternalTicketID *string

	CreatedAt time.Time
}

package models

import (
	"time"

	"github.com/google/uuid"
)

type ImportantURL struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID uuid.UUID `gorm:"type:uuid;not null;index" json:"incident_id"`

	Title string `json:"title"`
	URL   string `gorm:"not null" json:"url"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

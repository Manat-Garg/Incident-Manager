package models

import (
	"time"

	"github.com/google/uuid"
)

type Note struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID uuid.UUID `gorm:"type:uuid;not null;index" json:"incident_id"`

	Text   string `gorm:"not null" json:"text"`
	Author string `gorm:"not null" json:"author"`

	AuthorID          string `json:"author_id"`
	AuthorEmail       string `json:"author_email"`
	AuthorDisplayName string `json:"author_display_name"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Note) TableName() string { return "incident_notes" }

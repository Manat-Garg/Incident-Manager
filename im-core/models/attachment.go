package models

import (
	"time"

	"github.com/google/uuid"
)

type Attachment struct {
	ID         uuid.UUID `gorm:"primaryKey"`
	IncidentID uuid.UUID

	Name string
	Path string // local file path or S3 key
	URL  string // optional external URL

	CreatedAt time.Time
}

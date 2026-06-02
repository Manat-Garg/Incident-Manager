package models

import (
	"time"

	"github.com/google/uuid"
)

type Attachment struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	IncidentID  uuid.UUID `gorm:"type:uuid;not null;index"`
	FileName    string    `gorm:"not null"`
	ObjectKey   string    `gorm:"not null;uniqueIndex"`
	ContentType string
	FileSize    int64
	UploadedBy  uuid.UUID `gorm:"type:uuid"`
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Legacy fields (deprecated, kept for backward compatibility)
	Name string `gorm:"-"`
	Path string `gorm:"-"`
	URL  string `gorm:"-"`
}

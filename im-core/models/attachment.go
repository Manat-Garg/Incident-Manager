package models

import (
	"time"

	"github.com/google/uuid"
)

type Attachment struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	IncidentID  uuid.UUID `gorm:"type:uuid;not null;index" json:"incident_id"`
	FileName    string    `gorm:"not null" json:"file_name"`
	ObjectKey   string    `gorm:"not null;uniqueIndex" json:"object_key"`
	ContentType string    `json:"content_type"`
	FileSize    int64     `json:"file_size"`
	UploadedBy  uuid.UUID `gorm:"type:uuid" json:"uploaded_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Legacy fields (deprecated, kept for backward compatibility)
	Name string `gorm:"-" json:"name,omitempty"`
	Path string `gorm:"-" json:"path,omitempty"`
	URL  string `gorm:"-" json:"url,omitempty"`
}

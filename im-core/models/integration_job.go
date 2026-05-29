package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type JobStatus string

const (
	JobPending   JobStatus = "pending"
	JobRunning   JobStatus = "running"
	JobCompleted JobStatus = "completed"
	JobFailed    JobStatus = "failed"
)

type IntegrationJob struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	IncidentID uuid.UUID `gorm:"type:uuid;index" json:"incident_id"`

	Type     string `gorm:"not null" json:"type"`
	Provider string `json:"provider"`

	Status JobStatus `gorm:"not null" json:"status"`

	Attempts int `gorm:"default:0" json:"attempts"`

	LastError string     `json:"last_error"`
	NextRetry *time.Time `json:"next_retry_at"`

	Metadata datatypes.JSONMap `gorm:"type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

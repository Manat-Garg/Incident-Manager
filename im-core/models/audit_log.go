package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	ActorOID   string
	ActorEmail string
	Action     string
	Resource   string
	ResourceID string
	CreatedAt  time.Time
}

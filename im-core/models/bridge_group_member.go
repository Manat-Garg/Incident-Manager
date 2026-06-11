package models

import (
	"time"

	"github.com/google/uuid"
)

type BridgeGroupMember struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	GroupID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_group_user" json:"group_id"`
	UserID      string    `gorm:"not null;uniqueIndex:idx_group_user" json:"user_id"`
	DisplayName string    `gorm:"not null" json:"display_name"`
	Email       string    `gorm:"not null" json:"email"`
	CreatedAt   time.Time `json:"created_at"`
}

func (BridgeGroupMember) TableName() string {
	return "bridge_group_members"
}

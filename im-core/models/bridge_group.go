package models

import (
	"time"

	"github.com/google/uuid"
)

type BridgeGroup struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string    `gorm:"not null;uniqueIndex:idx_bridge_group_name" json:"name"`
	CreatedBy string    `gorm:"not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Members []BridgeGroupMember `gorm:"foreignKey:GroupID" json:"members"`
}

func (BridgeGroup) TableName() string {
	return "bridge_groups"
}

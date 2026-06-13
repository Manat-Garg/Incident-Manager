package plugins

import (
	"context"

	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
)

type MeetingParticipant struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Status      string `json:"status,omitempty"`
}

type BridgePlugin interface {
	Name() string

	CreateBridge(ctx context.Context, incident *models.Incident) (*models.Bridge, error)

	// - CLEAN CONTRACT
	AddParticipant(
		ctx context.Context,
		bridge *models.Bridge,
		email string,
		name string,
	) (datatypes.JSONMap, error)

	GetMeetingParticipants(ctx context.Context, bridge *models.Bridge) ([]MeetingParticipant, error)
}

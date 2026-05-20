package plugins

import (
	"context"

	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
)

type BridgePlugin interface {
	Name() string

	CreateBridge(ctx context.Context, incident *models.Incident) (*models.Bridge, error)

	// ✅ CLEAN CONTRACT
	AddParticipant(
		ctx context.Context,
		bridge *models.Bridge,
		email string,
		name string,
	) (datatypes.JSONMap, error)
}

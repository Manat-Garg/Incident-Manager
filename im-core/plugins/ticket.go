package plugins

import (
	"context"

	"github.com/sprinklr/im-core/models"
)

// TicketingPlugin defines hooks for ticket integrations.
//
// NOTE:
// OnUpdated is optional. Plugins that do not need update handling
// should implement it as a no-op:
//   func (...) error { return nil }

type TicketingPlugin interface {
	// Name returns the unique identifier for this plugin.
	Name() string

	OnCreated(ctx context.Context, incident *models.Incident) error
	OnUpdated(ctx context.Context, incident *models.Incident) error
	OnTransitioned(ctx context.Context, incident *models.Incident, from, to string) error
	OnTimelineEntry(ctx context.Context, incident *models.Incident, entry *models.TimelineEntry) error
	OnActionItemCreated(ctx context.Context, incident *models.Incident, item *models.ActionItem) error
}

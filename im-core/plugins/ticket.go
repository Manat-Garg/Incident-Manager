package plugins

import (
	"context"

	"github.com/sprinklr/im-core/models"
)

type TicketingPlugin interface {
	// Name returns the unique identifier for this plugin.
	Name() string

	OnCreated(ctx context.Context, incident *models.Incident) error
	OnTransitioned(ctx context.Context, incident *models.Incident, from, to string) error
	OnTimelineEntry(ctx context.Context, incident *models.Incident, entry *models.TimelineEntry) error
	OnActionItemCreated(ctx context.Context, incident *models.Incident, item *models.ActionItem) error
}

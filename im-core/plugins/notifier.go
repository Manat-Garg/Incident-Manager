package plugins

import (
	"context"

	"github.com/sprinklr/im-core/models"
)

// NotificationResult is a provider-agnostic response for on-call notifications.
type NotificationResult struct {
	Provider string `json:"provider"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	DedupKey string `json:"dedup_key,omitempty"`
}

// NotifierPlugin delivers on-call notifications for incidents.
type NotifierPlugin interface {
	Name() string
	NotifyOnCall(ctx context.Context, incident *models.Incident) (*NotificationResult, error)
}

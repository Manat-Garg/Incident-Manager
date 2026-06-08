package plugins

import "context"

// ServiceDiscoveryPlugin lists available services for incident creation.
// Provider-specific implementations live in sprinklr-im; im-core only knows this interface.
type ServiceDiscoveryPlugin interface {
	ListServices(ctx context.Context) ([]string, error)
}

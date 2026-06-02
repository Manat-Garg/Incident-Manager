package plugins

import (
	"context"

	"github.com/sprinklr/im-core/models"
)

// GovernanceRule is a custom rule evaluated during incident transitions.
type GovernanceRule interface {
	// Name returns the identifier used in workflow config to reference this rule.
	Name() string
	// Check determines whether the transition should be allowed.
	Check(ctx context.Context, incident *models.Incident) (passed bool, reason string, err error)
}

package governance

import (
	"context"
	"fmt"
	"strings"

	"github.com/sprinklr/im-core/models"
)

// CustomRule blocks closure until operational readiness checks pass.
//
// Policy: this rule enforces exactly two close-time gates, both backed by
// first-class data — rca_approved (the RCA entity) and owner_assigned (linked
// customer / Stakeholders).
//
// An earlier version enforced five more gates read from incident.Metadata
// flags (rca_doc_url, pagerduty_resolved, ticket_status_done,
// bridge_closed_or_transcript, action_items_open). Those flags stopped being
// populated once RCA and action items became first-class entities, so the
// checks no longer reflected reality (e.g. action_items_open was absent →
// closure was blocked for every incident). They are intentionally removed:
// ticket status lives in Jira, bridge "closed" had no first-class state, and
// PagerDuty resolution is async — none have authoritative local state to gate
// on. If any must return as a hard gate, back it with real data (e.g. an
// action_items table query) rather than a metadata flag.
type CustomRule struct{}

// NewCustomRule creates a new governance rule instance.
func NewCustomRule() *CustomRule {
	return &CustomRule{}
}

// Name returns the identifier referenced in the workflow config.
func (r *CustomRule) Name() string {
	return "custom_rule"
}

// Check validates governance blockers defined for closure.
func (r *CustomRule) Check(_ context.Context, incident *models.Incident) (bool, string, error) {
	if incident == nil {
		return false, "incident is required", nil
	}

	if incident.Metadata == nil {
		return false, "governance metadata missing", nil
	}

	missing := []string{}

	rcaApproved := false
	if incident.RCA != nil {
		rcaApproved = incident.RCA.Status == string(models.RCAStatusApproved)
	} else {
		// Fallback for backward compatibility when RCA is not preloaded
		rcaApproved = getBool(incident.Metadata, "rca_approved")
	}
	if !rcaApproved {
		missing = append(missing, "rca_approved")
	}

	// Stakeholder is satisfied by a linked customer, an assigned stakeholder
	// (from the incident's Stakeholders section), or a stakeholder set in metadata.
	if incident.CustomerID == nil && len(incident.Stakeholders) == 0 && getString(incident.Metadata, "stakeholder") == "" {
		missing = append(missing, "owner_assigned")
	}

	if len(missing) > 0 {
		return false, fmt.Sprintf("missing: %s", strings.Join(missing, ", ")), nil
	}

	return true, "", nil
}

func getBool(metadata map[string]any, key string) bool {
	value, ok := metadata[key]
	if !ok {
		return false
	}
	if b, ok := value.(bool); ok {
		return b
	}
	return false
}

func getString(metadata map[string]any, key string) string {
	value, ok := metadata[key]
	if !ok {
		return ""
	}
	if s, ok := value.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

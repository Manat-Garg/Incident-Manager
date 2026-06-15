package governance

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sprinklr/im-core/models"
)

// CustomRule blocks closure until operational readiness checks pass.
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

	if getString(incident.Metadata, "rca_doc_url") == "" {
		missing = append(missing, "rca_doc_url")
	}

	if getNestedString(incident.Metadata, "oncall_notify", "resolve_status") != "sent" {
		missing = append(missing, "pagerduty_resolved")
	}

	if !strings.EqualFold(getString(incident.Metadata, "ticket_status"), "done") {
		missing = append(missing, "ticket_status_done")
	}

	if !getBool(incident.Metadata, "bridge_closed") && getString(incident.Metadata, "transcript_url") == "" {
		missing = append(missing, "bridge_closed_or_transcript")
	}

	if getInt(incident.Metadata, "action_items_open") != 0 {
		missing = append(missing, "action_items_open")
	}

	if incident.CustomerID == nil && getString(incident.Metadata, "stakeholder") == "" {
		missing = append(missing, "stakeholder_assigned")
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

func getNestedString(metadata map[string]any, parentKey, childKey string) string {
	parent, ok := metadata[parentKey].(map[string]any)
	if !ok {
		return ""
	}
	if s, ok := parent[childKey].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func getInt(metadata map[string]any, key string) int {
	value, ok := metadata[key]
	if !ok {
		return -1
	}
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return int(i)
		}
	}
	return -1
}

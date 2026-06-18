package importcso

import (
	"fmt"
	"strings"
	"time"
)

func normalizeSeverity(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "critical", "blocker", "highest", "p0", "sev0":
		return "SEV0"
	case "high", "major", "p1", "sev1":
		return "SEV1"
	case "medium", "moderate", "p2", "sev2":
		return "SEV2"
	case "low", "minor", "p3", "sev3", "info":
		return "SEV3"
	default:
		return "SEV3"
	}
}

func normalizeState(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "open", "new", "created", "confirmed", "investigating", "triaging", "in progress", "in_progress":
		return "open"
	case "mitigated", "resolved (mitigated)", "resolved(mitigated)", "closed (mitigated)", "resolved (automated)", "closed (automated)":
		return "mitigated"
	case "root caused", "rootcaused", "root_caused", "resolved (root caused)":
		return "root_caused"
	case "resolved", "closed", "done", "complete", "completed":
		return "resolved"
	case "reopened":
		return "open"
	case "cancelled", "canceled", "aborted":
		return "cancelled"
	default:
		return "open"
	}
}

func normalizeEnvironment(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "prod", "production":
		return "production"
	case "staging", "stage", "stg":
		return "staging"
	case "dev", "development":
		return "development"
	case "qa", "test":
		return "qa"
	default:
		return "production"
	}
}

func normalizeCause(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "deployment", "deploy", "release", "code_change", "code change":
		return "deployment"
	case "infrastructure", "infra", "hardware", "network", "cloud":
		return "infrastructure"
	case "configuration", "config", "misconfiguration":
		return "configuration"
	case "third_party", "third-party", "external", "dependency", "vendor":
		return "third_party"
	case "data_issue", "data", "corruption":
		return "data_issue"
	case "security", "vulnerability", "breach":
		return "security"
	case "human_error", "human error", "operator_error", "mistake":
		return "human_error"
	case "unknown":
		return "unknown"
	default:
		return s
	}
}

func normalizeSource(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "jira", "atlassian":
		return "jira"
	case "pagerduty", "pager_duty":
		return "pagerduty"
	case "datadog", "data_dog":
		return "datadog"
	case "newrelic", "new_relic":
		return "newrelic"
	case "splunk":
		return "splunk"
	case "grafana":
		return "grafana"
	case "manual", "user":
		return "manual"
	case "opsgenie", "ops_genie":
		return "opsgenie"
	default:
		return "jira"
	}
}

func computeMTTD(row map[string]string, detectedAt *time.Time) string {
	if detectedAt == nil {
		return ""
	}
	mttdStr := getFirst(row, "MTTD", "Mean Time To Detect", "Time to Detect")
	if mttdStr != "" {
		if d, err := parseDuration(mttdStr); err == nil {
			return d
		}
	}
	createdStr := getFirst(row, "Created", "Issue Created", "Created Date")
	if createdStr != "" {
		if createdAt, err := parseTimestamp(createdStr); err == nil {
			return formatDuration(detectedAt.Sub(*createdAt))
		}
	}
	return ""
}

func parseBoolLike(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "true", "yes", "1", "y", "t":
		return true
	default:
		return false
	}
}

func extractEmail(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "<") && strings.Contains(s, ">") {
		start := strings.Index(s, "<")
		end := strings.Index(s, ">")
		if start >= 0 && end > start {
			return strings.TrimSpace(s[start+1 : end])
		}
	}
	return s
}

func formatList(items []string) string {
	var result []string
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return strings.Join(result, ", ")
}

// extendedDetailsArrayFields are the keys that must be stored as []string.
var extendedDetailsArrayFields = []string{
	"attachments",
	"causes",
	"components",
	"customers",
	"functional_solutions",
	"impacted_environments",
	"regions",
	"source_of_requests",
}

// extendedDetailsStringFields are the keys that must be stored as string.
var extendedDetailsStringFields = []string{
	"additional_notes",
	"assignee",
	"assignee_email",
	"mttd",
}

// normalizeExtendedDetails enforces the expected schema for extended details.
// Array fields are coerced to []string; string fields are coerced to string.
func normalizeExtendedDetails(details map[string]interface{}) map[string]interface{} {
	if details == nil {
		details = make(map[string]interface{})
	}

	for _, key := range extendedDetailsArrayFields {
		details[key] = toStringSlice(details[key])
	}

	for _, key := range extendedDetailsStringFields {
		details[key] = toString(details[key])
	}

	return details
}

// validateExtendedDetails returns an error if any array field is not a []string.
func validateExtendedDetails(details map[string]interface{}) error {
	for _, key := range extendedDetailsArrayFields {
		val, ok := details[key]
		if !ok {
			continue
		}
		if _, isSlice := val.([]string); !isSlice {
			return fmt.Errorf("extended_details[%s] must be []string, got %T", key, val)
		}
	}
	return nil
}

// toStringSlice coerces a value to a []string, handling nil, string, []string, and []interface{}.
func toStringSlice(v interface{}) []string {
	if v == nil {
		return []string{}
	}

	switch val := v.(type) {
	case string:
		if strings.TrimSpace(val) == "" {
			return []string{}
		}
		return dedupeTrimmed(splitList(val))
	case []string:
		return dedupeTrimmed(val)
	case []interface{}:
		var out []string
		for _, item := range val {
			s := fmt.Sprintf("%v", item)
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return dedupeTrimmed(out)
	default:
		s := fmt.Sprintf("%v", val)
		s = strings.TrimSpace(s)
		if s == "" {
			return []string{}
		}
		return []string{s}
	}
}

// toString coerces a value to a string, handling nil, string, and []string.
func toString(v interface{}) string {
	if v == nil {
		return ""
	}

	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case []string:
		return formatList(val)
	case []interface{}:
		var parts []string
		for _, item := range val {
			s := fmt.Sprintf("%v", item)
			s = strings.TrimSpace(s)
			if s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", val))
	}
}

// dedupeTrimmed removes duplicates (case-insensitive) while preserving order.
func dedupeTrimmed(items []string) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			result = append(result, s)
		}
	}
	return result
}

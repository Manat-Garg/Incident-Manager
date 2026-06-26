package csoseed

import (
	"fmt"
	"strings"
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
		if key == "customers" {
			details[key] = toCustomerSlice(details[key])
			continue
		}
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

// toCustomerSlice coerces customer values without splitting on commas because
// commas are valid inside customer names.
func toCustomerSlice(v interface{}) []string {
	if v == nil {
		return []string{}
	}

	switch val := v.(type) {
	case string:
		if strings.TrimSpace(val) == "" {
			return []string{}
		}
		return dedupeTrimmed(splitCustomerList(val))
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

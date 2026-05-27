package pagerduty

import "testing"

func TestMapSeverity(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"sev0", "sev0", "critical"},
		{"sev1", "SeV1", "critical"},
		{"p1", "p1", "critical"},
		{"critical", "critical", "critical"},
		{"sev2", "sev2", "error"},
		{"high", "HIGH", "error"},
		{"sev3", "sev3", "warning"},
		{"medium", "medium", "warning"},
		{"sev4", "sev4", "info"},
		{"info", "info", "info"},
		{"unknown", "weird", "warning"},
	}

	for _, tc := range cases {
		if got := mapSeverity(tc.input); got != tc.expected {
			t.Errorf("%s: expected %q, got %q", tc.name, tc.expected, got)
		}
	}
}

func TestRegionFromMetadata(t *testing.T) {
	cases := []struct {
		name     string
		input    map[string]any
		expected string
	}{
		{"nil", nil, ""},
		{"direct", map[string]any{"region": "us-east-1"}, "us-east-1"},
		{"regions", map[string]any{"regions": []any{"eu-west-1"}}, "eu-west-1"},
		{"extended", map[string]any{"extended_details": map[string]any{"region": "ap-south-1"}}, "ap-south-1"},
		{"extended_regions", map[string]any{"extended_details": map[string]any{"regions": []any{"sa-east-1"}}}, "sa-east-1"},
	}

	for _, tc := range cases {
		if got := regionFromMetadata(tc.input); got != tc.expected {
			t.Errorf("%s: expected %q, got %q", tc.name, tc.expected, got)
		}
	}
}

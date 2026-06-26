package pagerduty

import (
	"testing"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
)

func TestIncidentSummary_BridgeURL(t *testing.T) {
	incidentID := uuid.New()
	cases := []struct {
		name     string
		incident *models.Incident
		want     string
	}{
		{
			name:     "no display_id, no bridge",
			incident: &models.Incident{Title: "DB outage"},
			want:     "DB outage",
		},
		{
			name:     "display_id, no bridge",
			incident: &models.Incident{Title: "DB outage", DisplayID: "INC-001"},
			want:     "DB outage (INC-001)",
		},
		{
			name: "display_id + bridge URL",
			incident: &models.Incident{
				Title:     "DB outage",
				DisplayID: "INC-001",
				Bridges:   []models.Bridge{{ID: uuid.New(), IncidentID: incidentID, Provider: "teams", URL: "https://teams.microsoft.com/l/meetup-join/abc"}},
			},
			want: "DB outage (INC-001) | Bridge: https://teams.microsoft.com/l/meetup-join/abc",
		},
		{
			name: "bridge with empty URL — not appended",
			incident: &models.Incident{
				Title:     "DB outage",
				DisplayID: "INC-001",
				Bridges:   []models.Bridge{{ID: uuid.New(), IncidentID: incidentID, Provider: "teams", URL: ""}},
			},
			want: "DB outage (INC-001)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := incidentSummary(tc.incident); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMapSeverity(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"sev0", "sev0", "critical"},
		{"p0", "p0", "critical"},
		{"critical", "critical", "critical"},
		{"sev1", "SeV1", "error"},
		{"high", "HIGH", "error"},
		{"sev2", "sev2", "warning"},
		{"medium", "medium", "warning"},
		{"sev3", "sev3", "info"},
		{"low", "low", "info"},
		{"info", "info", "info"},
		{"unknown", "weird", "warning"},
	}

	for _, tc := range cases {
		if got := mapSeverity(tc.input); got != tc.expected {
			t.Errorf("%s: expected %q, got %q", tc.name, tc.expected, got)
		}
	}
}

func TestCustomDetailsForIncident_BridgeURL(t *testing.T) {
	incidentID := uuid.New()
	bridgeID := uuid.New()

	cases := []struct {
		name               string
		bridges            []models.Bridge
		wantBridgeURL      string
		wantBridgeProvider string
	}{
		{
			name:    "no bridges — bridge_url absent",
			bridges: nil,
		},
		{
			name: "bridge with URL — included in details",
			bridges: []models.Bridge{
				{ID: bridgeID, IncidentID: incidentID, Provider: "teams", URL: "https://teams.microsoft.com/l/meetup-join/abc123"},
			},
			wantBridgeURL:      "https://teams.microsoft.com/l/meetup-join/abc123",
			wantBridgeProvider: "teams",
		},
		{
			name: "bridge with empty URL — skipped",
			bridges: []models.Bridge{
				{ID: bridgeID, IncidentID: incidentID, Provider: "teams", URL: ""},
			},
		},
		{
			name: "multiple bridges — first URL wins",
			bridges: []models.Bridge{
				{ID: uuid.New(), IncidentID: incidentID, Provider: "teams", URL: "https://teams.microsoft.com/first"},
				{ID: uuid.New(), IncidentID: incidentID, Provider: "zoom", URL: "https://zoom.us/second"},
			},
			wantBridgeURL:      "https://teams.microsoft.com/first",
			wantBridgeProvider: "teams",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			incident := &models.Incident{
				ID:      incidentID,
				Title:   "test incident",
				Bridges: tc.bridges,
			}

			details := customDetailsForIncident(incident)

			gotURL, _ := details["bridge_url"].(string)
			gotProvider, _ := details["bridge_provider"].(string)

			if gotURL != tc.wantBridgeURL {
				t.Errorf("bridge_url = %q, want %q", gotURL, tc.wantBridgeURL)
			}
			if gotProvider != tc.wantBridgeProvider {
				t.Errorf("bridge_provider = %q, want %q", gotProvider, tc.wantBridgeProvider)
			}
		})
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

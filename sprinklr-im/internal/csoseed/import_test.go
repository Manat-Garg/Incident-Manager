package csoseed

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestNormalizeHeader(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Issue key", "issue key"},
		{"  Custom   field (Customer/s)  ", "custom field (customer/s)"},
		{"Components.1", "components.1"},
	}
	for _, c := range cases {
		got := normalizeHeader(c.in)
		if got != c.want {
			t.Errorf("normalizeHeader(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestGetFirst(t *testing.T) {
	row := map[string]string{
		"issue key": "ABC-123",
		"summary":   "Test summary",
	}
	if got := getFirst(row, "Issue key", "issue_key"); got != "ABC-123" {
		t.Errorf("getFirst = %q; want ABC-123", got)
	}
	if got := getFirst(row, "Missing"); got != "" {
		t.Errorf("getFirst missing = %q; want empty", got)
	}
}

func TestGetRepeated(t *testing.T) {
	row := map[string]string{
		"components":   "api",
		"components.1": "database",
		"components.2": "cache",
		"comment":      "first",
		"comment.1":    "second",
	}
	comps := getRepeated(row, "Components")
	if len(comps) != 3 {
		t.Fatalf("expected 3 components, got %d: %v", len(comps), comps)
	}
	comments := getRepeated(row, "Comment")
	if len(comments) != 2 {
		t.Fatalf("expected 2 comments, got %d: %v", len(comments), comments)
	}
}

func TestParseTimestamp(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"2026-01-10T10:00:00Z", "2026-01-10T10:00:00Z"},
		{"2026-01-10T10:00:00.000Z", "2026-01-10T10:00:00Z"},
		{"2026-01-10 10:00:00", "2026-01-10T10:00:00Z"},
		{"2026-01-10", "2026-01-10T00:00:00Z"},
		{"10/Jan/26 10:00 AM", "2026-01-10T10:00:00Z"},
	}
	for _, c := range cases {
		got, err := parseTimestamp(c.in)
		if err != nil {
			t.Errorf("parseTimestamp(%q) error: %v", c.in, err)
			continue
		}
		if got.Format(time.RFC3339) != c.want {
			t.Errorf("parseTimestamp(%q) = %s; want %s", c.in, got.Format(time.RFC3339), c.want)
		}
	}
}

func TestParseDuration(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"1h30m", "1h30m"},
		{"90", "1h 30m"},
		{"3600s", "3600s"},
	}
	for _, c := range cases {
		got, err := parseDuration(c.in)
		if err != nil {
			t.Errorf("parseDuration(%q) error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseDuration(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeSeverity(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Critical", "SEV0"},
		{"Blocker", "SEV0"},
		{"Highest", "SEV0"},
		{"P0", "SEV0"},
		{"SEV0", "SEV0"},
		{"High", "SEV1"},
		{"Major", "SEV1"},
		{"P1", "SEV1"},
		{"SEV1", "SEV1"},
		{"Medium", "SEV2"},
		{"Moderate", "SEV2"},
		{"P2", "SEV2"},
		{"SEV2", "SEV2"},
		{"Low", "SEV3"},
		{"Minor", "SEV3"},
		{"P3", "SEV3"},
		{"SEV3", "SEV3"},
		{"Info", "SEV3"},
		{"unknown", "SEV3"},
		{"", "SEV3"},
	}
	for _, c := range cases {
		got := normalizeSeverity(c.in)
		if got != c.want {
			t.Errorf("normalizeSeverity(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestIsURL(t *testing.T) {
	if !isURL("https://example.com") {
		t.Error("expected https://example.com to be URL")
	}
	if isURL("not-a-url") {
		t.Error("expected not-a-url to not be URL")
	}
}

func TestIsEmailLike(t *testing.T) {
	if !isEmailLike("user@example.com") {
		t.Error("expected user@example.com to be email")
	}
	if isEmailLike("not-an-email") {
		t.Error("expected not-an-email to not be email")
	}
}

func TestMapRowDirectExtendedDetails(t *testing.T) {
	row := map[string]string{
		"issue key":               "CSO-101",
		"summary":                 "API outage",
		"status":                  "Resolved",
		"created":                 "2026-01-10T10:00:00Z",
		"updated":                 "2026-01-10T14:00:00Z",
		"priority":                "High",
		"custom field (severity)": "SEV1",
		"affected_service":        "public_api",
		"team":                    "api_reliability",
		"assignee":                "bob",
		"assignee_email":          "bob@example.com",
		"additional_notes":        "Some notes here",
		"attachments":             "https://a.com/1.pdf, https://a.com/2.pdf",
		"causes":                  "infra_issue, config_issue",
		"components":              "api, database",
		"customers":               "acme_retail",
		"functional_solutions":    "restart, scale up",
		"impacted_environments":   "prod, staging",
		"regions":                 "us, europe",
		"source_of_requests":      "monitoring",
		"mttd":                    "15m",
		"comment":                 "First comment",
		"comment.1":               "Second comment",
	}

	opts := MapOptions{
		CommentsLimit: 5,
	}

	m, warnings, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped row")
	}

	// Direct extended details mapping
	ed := m.ExtendedDetails
	if ed["additional_notes"] != "Some notes here" {
		t.Errorf("additional_notes = %q; want Some notes here", ed["additional_notes"])
	}
	if ed["assignee"] != "bob" {
		t.Errorf("assignee = %q; want bob", ed["assignee"])
	}
	if ed["assignee_email"] != "bob@example.com" {
		t.Errorf("assignee_email = %q; want bob@example.com", ed["assignee_email"])
	}
	if ed["mttd"] != "15m" {
		t.Errorf("mttd = %q; want 15m", ed["mttd"])
	}

	// Array fields must be []string
	attachments := ed["attachments"].([]string)
	if len(attachments) != 2 {
		t.Errorf("attachments = %d; want 2", len(attachments))
	}
	causes := ed["causes"].([]string)
	if len(causes) != 2 {
		t.Errorf("causes = %d; want 2", len(causes))
	}
	components := ed["components"].([]string)
	if len(components) != 2 {
		t.Errorf("components = %d; want 2", len(components))
	}

	// No assignee in stakeholders
	for _, s := range m.Stakeholders {
		if s.DisplayName == "bob" {
			t.Error("assignee should not be added to stakeholders")
		}
	}

	if len(warnings) > 0 {
		t.Logf("warnings: %v", warnings)
	}
}

func TestMapRowMissingTeamAndService(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-102",
		"summary":   "Missing fields test",
		"status":    "Open",
		"created":   "2026-01-10T10:00:00Z",
	}

	opts := MapOptions{}

	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped row")
	}

	if m.Service != "" {
		t.Errorf("Service = %q; want empty string", m.Service)
	}
	if m.Team != "" {
		t.Errorf("Team = %q; want empty string", m.Team)
	}
}

func TestMapRowTeamsLinkCreatesBridge(t *testing.T) {
	row := map[string]string{
		"issue key":      "CSO-103",
		"summary":        "Teams link test",
		"status":         "Open",
		"created":        "2026-01-10T10:00:00Z",
		"teams_link":     "https://teams.microsoft.com/l/meetup-join/19%3ameeting_xxx",
		"external_links": "https://example.com/doc.pdf",
	}

	opts := MapOptions{}

	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped row")
	}

	foundTeams := false
	for _, b := range m.Bridges {
		if b.Provider == "teams" {
			foundTeams = true
			if b.URL != "https://teams.microsoft.com/l/meetup-join/19%3ameeting_xxx" {
				t.Errorf("Bridge.URL = %q", b.URL)
			}
		}
	}
	if !foundTeams {
		t.Fatal("expected bridge from teams_link")
	}

	// Teams link should NOT be in URLs
	for _, u := range m.URLs {
		if strings.Contains(u.URL, "teams.microsoft.com") {
			t.Error("Teams link should not be in important_urls")
		}
	}

	// External link should still be in URLs
	if len(m.URLs) != 1 {
		t.Errorf("URLs = %d; want 1", len(m.URLs))
	}
}

func TestMapRowDemoModeSynthesis(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-104",
		"summary":   "Closed without RCA",
		"status":    "Closed",
		"created":   "2026-01-10T10:00:00Z",
		"updated":   "2026-01-10T16:00:00Z",
		"resolved":  "2026-01-10T14:00:00Z",
	}

	opts := MapOptions{
		DemoMode: true,
	}

	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped row")
	}

	if m.State != "investigating" {
		t.Errorf("State = %q; want investigating without closed timestamp", m.State)
	}
	if m.RCA == nil {
		t.Error("expected synthetic RCA in demo mode")
	} else if m.RCA.Status != "approved" {
		t.Errorf("RCA status = %q; want approved", m.RCA.Status)
	}
}

func TestMapRowNoHistoricalMetadataKeys(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-105",
		"summary":   "Metadata key test",
		"status":    "Open",
		"created":   "2026-01-10T10:00:00Z",
	}

	opts := MapOptions{}

	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped row")
	}

	// Timeline messages should not contain "Historical"
	for _, te := range m.TimelineEntries {
		if strings.Contains(te.Message, "Historical") {
			t.Errorf("timeline message contains 'Historical': %q", te.Message)
		}
	}

	// Extended details should use source_* not historical_*
	for k := range m.ExtendedDetails {
		if strings.HasPrefix(k, "historical_") {
			t.Errorf("extended details contains historical_* key: %q", k)
		}
	}
}

func TestReadCSV(t *testing.T) {
	input := `Issue key,Summary,Status,Created
CSO-1,Test 1,Open,2026-01-10T10:00:00Z
CSO-2,Test 2,Resolved,2026-01-10T11:00:00Z`

	rows, err := readCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("readCSV error: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0]["issue key"] != "CSO-1" {
		t.Errorf("row[0] issue key = %q", rows[0]["issue key"])
	}
	if rows[1]["summary"] != "Test 2" {
		t.Errorf("row[1] summary = %q", rows[1]["summary"])
	}
}

func TestRowChecksum(t *testing.T) {
	row1 := map[string]string{"a": "1", "b": "2"}
	row2 := map[string]string{"b": "2", "a": "1"}
	if rowChecksum(row1) != rowChecksum(row2) {
		t.Error("expected deterministic checksum")
	}
}

func TestBuildJiraURL(t *testing.T) {
	cases := []struct {
		baseURL  string
		issueKey string
		want     string
	}{
		{"https://sprinklr.atlassian.net", "CSO-3303", "https://sprinklr.atlassian.net/browse/CSO-3303"},
		{"https://sprinklr.atlassian.net/", "CSO-3303", "https://sprinklr.atlassian.net/browse/CSO-3303"},
		{"https://sprinklr.atlassian.net/browse", "CSO-3303", "https://sprinklr.atlassian.net/browse/CSO-3303"},
		{"https://sprinklr.atlassian.net/browse/", "CSO-3303", "https://sprinklr.atlassian.net/browse/CSO-3303"},
		{"https://custom.example.com", "CSO-3303", "https://custom.example.com/browse/CSO-3303"},
		{"", "CSO-3303", ""},
	}
	for _, c := range cases {
		got := buildJiraURL(c.baseURL, c.issueKey)
		if got != c.want {
			t.Errorf("buildJiraURL(%q, %q) = %q; want %q", c.baseURL, c.issueKey, got, c.want)
		}
	}
}

func TestServiceMappingPriority(t *testing.T) {
	row := map[string]string{
		"issue key":                       "CSO-201",
		"summary":                         "Affected Service priority",
		"status":                          "Open",
		"created":                         "2026-01-10T10:00:00Z",
		"custom field (affected service)": "Care Console",
		"product":                         "Sprinklr Service",
	}
	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Service != "Care Console" {
		t.Errorf("Service = %q; want Care Console", m.Service)
	}
}

func TestServiceProductFallback(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-202",
		"summary":   "Product fallback",
		"status":    "Open",
		"created":   "2026-01-10T10:00:00Z",
		"product":   "Sprinklr Insights",
	}
	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Service != "Sprinklr Insights" {
		t.Errorf("Service = %q; want Sprinklr Insights", m.Service)
	}
}

func TestServiceEmptyFallback(t *testing.T) {
	row := map[string]string{
		"issue key":  "CSO-203",
		"summary":    "Empty service",
		"status":     "Open",
		"created":    "2026-01-10T10:00:00Z",
		"components": "Kafka",
	}
	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Service != "" {
		t.Errorf("Service = %q; want empty string", m.Service)
	}
}

func TestServiceNoOldFallback(t *testing.T) {
	row := map[string]string{
		"issue key":   "CSO-204",
		"summary":     "No old fallback",
		"status":      "Open",
		"created":     "2026-01-10T10:00:00Z",
		"project key": "CSO",
	}
	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Service == "CSO" || m.Service == "platform" || m.Service == "product" || m.Service == "platform_ops" {
		t.Errorf("Service = %q; should not fallback to project key or synthetic values", m.Service)
	}
}

func TestNormalizeExtendedDetailsComponentsString(t *testing.T) {
	input := map[string]interface{}{
		"components": "Kafka",
	}
	out := normalizeExtendedDetails(input)
	got := out["components"].([]string)
	want := []string{"Kafka"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Errorf("components = %v; want %v", got, want)
	}
}

func TestNormalizeExtendedDetailsCustomersString(t *testing.T) {
	input := map[string]interface{}{
		"customers": "Acme, Inc.",
	}
	out := normalizeExtendedDetails(input)
	got := out["customers"].([]string)
	want := []string{"Acme, Inc."}
	if len(got) != len(want) || got[0] != want[0] {
		t.Errorf("customers = %v; want %v", got, want)
	}
}

func TestBuildExtendedDetailsCustomersParsing(t *testing.T) {
	customerField := normalizeHeader("Custom field (Customer/s)")

	tests := []struct {
		name string
		row  map[string]string
		want []string
	}{
		{
			name: "single customer with comma in name",
			row: map[string]string{
				customerField: "Acme, Inc.",
			},
			want: []string{"Acme, Inc."},
		},
		{
			name: "customers across multiple columns",
			row: map[string]string{
				customerField:        "Acme, Inc.",
				customerField + ".1": "Globex",
			},
			want: []string{"Acme, Inc.", "Globex"},
		},
		{
			name: "duplicate customers across columns",
			row: map[string]string{
				customerField:        "Acme, Inc.",
				customerField + ".1": " acme, inc. ",
			},
			want: []string{"Acme, Inc."},
		},
		{
			name: "empty customer columns ignored",
			row: map[string]string{
				customerField:        " ",
				customerField + ".1": "Globex",
				customerField + ".2": "",
			},
			want: []string{"Globex"},
		},
		{
			name: "safe multi customer delimiters",
			row: map[string]string{
				customerField: "Acme, Inc.; Globex\nInitech|Umbrella",
			},
			want: []string{"Acme, Inc.", "Globex", "Initech", "Umbrella"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := buildExtendedDetails(tt.row)
			got := out["customers"].([]string)
			if !sameStrings(got, tt.want) {
				t.Fatalf("customers = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestNormalizeExtendedDetailsRegionsCommaSeparated(t *testing.T) {
	input := map[string]interface{}{
		"regions": "US-East,US-West",
	}
	out := normalizeExtendedDetails(input)
	got := out["regions"].([]string)
	want := []string{"US-East", "US-West"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("regions = %v; want %v", got, want)
	}
}

func TestNormalizeExtendedDetailsFunctionalSolutionsEmpty(t *testing.T) {
	input := map[string]interface{}{
		"functional_solutions": "",
	}
	out := normalizeExtendedDetails(input)
	got := out["functional_solutions"].([]string)
	if len(got) != 0 {
		t.Errorf("functional_solutions = %v; want empty slice", got)
	}
}

func TestNormalizeExtendedDetailsNilInput(t *testing.T) {
	out := normalizeExtendedDetails(nil)
	for _, key := range extendedDetailsArrayFields {
		got := out[key].([]string)
		if len(got) != 0 {
			t.Errorf("%s = %v; want empty slice", key, got)
		}
	}
	for _, key := range extendedDetailsStringFields {
		got := out[key].(string)
		if got != "" {
			t.Errorf("%s = %q; want empty string", key, got)
		}
	}
}

func TestNormalizeExtendedDetailsStringFields(t *testing.T) {
	input := map[string]interface{}{
		"additional_notes": "  Some notes  ",
		"assignee":         "  bob  ",
		"assignee_email":   "  bob@example.com  ",
		"mttd":             "  15m  ",
	}
	out := normalizeExtendedDetails(input)
	if out["additional_notes"] != "Some notes" {
		t.Errorf("additional_notes = %q", out["additional_notes"])
	}
	if out["assignee"] != "bob" {
		t.Errorf("assignee = %q", out["assignee"])
	}
	if out["assignee_email"] != "bob@example.com" {
		t.Errorf("assignee_email = %q", out["assignee_email"])
	}
	if out["mttd"] != "15m" {
		t.Errorf("mttd = %q", out["mttd"])
	}
}

func TestNormalizeExtendedDetailsArrayFromSlice(t *testing.T) {
	input := map[string]interface{}{
		"components": []string{"Kafka", " Redis ", "Kafka"},
	}
	out := normalizeExtendedDetails(input)
	got := out["components"].([]string)
	want := []string{"Kafka", "Redis"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("components = %v; want %v", got, want)
	}
}

func TestNormalizeExtendedDetailsArrayFromInterfaceSlice(t *testing.T) {
	input := map[string]interface{}{
		"regions": []interface{}{"US-East", " US-West ", "US-East"},
	}
	out := normalizeExtendedDetails(input)
	got := out["regions"].([]string)
	want := []string{"US-East", "US-West"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("regions = %v; want %v", got, want)
	}
}

func TestNormalizeExtendedDetailsPipeAndSemicolon(t *testing.T) {
	input := map[string]interface{}{
		"causes": "infra_issue|config_issue",
	}
	out := normalizeExtendedDetails(input)
	got := out["causes"].([]string)
	want := []string{"infra_issue", "config_issue"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("causes = %v; want %v", got, want)
	}
}

func TestValidateExtendedDetailsPasses(t *testing.T) {
	input := map[string]interface{}{
		"components": []string{"api"},
		"customers":  []string{"acme"},
	}
	if err := validateExtendedDetails(input); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

func TestValidateExtendedDetailsFailsOnString(t *testing.T) {
	input := map[string]interface{}{
		"components": "api",
	}
	if err := validateExtendedDetails(input); err == nil {
		t.Error("expected validation error for string in array field")
	}
}

func TestClosedAtSetsStateToClosed(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-501",
		"summary":   "Closed incident",
		"status":    "Resolved",
		"created":   "2026-01-10T10:00:00Z",
		"closed_at": "2026-01-10T14:00:00Z",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.State != "closed" {
		t.Errorf("State = %q; want closed when closed_at is present", m.State)
	}
	if m.ClosedAt == nil {
		t.Fatal("expected ClosedAt to be set")
	}

	// Should have closed state timing
	foundClosed := false
	for _, st := range m.StateTimings {
		if st.State == "closed" {
			foundClosed = true
		}
	}
	if !foundClosed {
		t.Error("expected closed state_timing when closed_at is present")
	}
}

func TestClosedAtOverridesStatus(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-502",
		"summary":   "Status overridden",
		"status":    "Open",
		"created":   "2026-01-10T10:00:00Z",
		"closed_at": "2026-01-10T12:00:00Z",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.State != "closed" {
		t.Errorf("State = %q; want closed even when Status is Open", m.State)
	}
}

func TestNoClosedAtKeepsStateInvestigating(t *testing.T) {
	for _, status := range []string{"Done", "Resolved", "Closed"} {
		row := map[string]string{
			"issue key": "CSO-503",
			"summary":   "Not closed without closed timestamp",
			"status":    status,
			"created":   "2026-01-10T10:00:00Z",
			"resolved":  "2026-01-10T12:00:00Z",
		}

		m, _, errs := mapRow(row, MapOptions{})
		if len(errs) > 0 {
			t.Fatalf("unexpected errors for status %q: %v", status, errs)
		}
		if m.State != "investigating" {
			t.Errorf("status %q mapped State = %q; want investigating without closed timestamp", status, m.State)
		}
	}
}

func TestMultipleURLsInOneField(t *testing.T) {
	row := map[string]string{
		"issue key":      "CSO-504",
		"summary":        "Multiple URLs",
		"status":         "Open",
		"created":        "2026-01-10T10:00:00Z",
		"external_links": "https://example.com/doc1.pdf, https://example.com/doc2.pdf",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(m.URLs) != 2 {
		t.Errorf("URLs = %d; want 2", len(m.URLs))
	}
}

func TestImportantURLRecognizesNewFields(t *testing.T) {
	row := map[string]string{
		"issue key":           "CSO-505",
		"summary":             "URL fields test",
		"status":              "Open",
		"created":             "2026-01-10T10:00:00Z",
		"runbook_url":         "https://wiki.example.com/runbook",
		"customer_brief_link": "https://docs.example.com/brief",
		"production_url":      "https://app.example.com",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	urls := make(map[string]string)
	for _, u := range m.URLs {
		urls[u.Title] = u.URL
	}

	if urls["Runbook"] != "https://wiki.example.com/runbook" {
		t.Errorf("runbook URL missing or wrong: %v", urls)
	}
	if urls["Customer Brief"] != "https://docs.example.com/brief" {
		t.Errorf("customer brief URL missing or wrong: %v", urls)
	}
	if urls["Production URL"] != "https://app.example.com" {
		t.Errorf("production URL missing or wrong: %v", urls)
	}
}

func TestNoNotesCreated(t *testing.T) {
	row := map[string]string{
		"issue key":   "CSO-401",
		"summary":     "No notes test",
		"status":      "Open",
		"created":     "2026-01-10T10:00:00Z",
		"description": "Some description",
		"comment":     "Some comment",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped row")
	}

	// There is no Notes field on MappedRow anymore
	// This test verifies mapRow does not panic and does not create notes data
}

func TestDescriptionOnlyFromDescriptionField(t *testing.T) {
	row := map[string]string{
		"issue key": "CSO-402",
		"summary":   "Description test",
		"status":    "Open",
		"created":   "2026-01-10T10:00:00Z",
		"details":   "This is details, not description",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Description != "" {
		t.Errorf("Description = %q; want empty string when only 'details' column exists", m.Description)
	}

	row["description"] = "Real description"
	m, _, errs = mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Description != "Real description" {
		t.Errorf("Description = %q; want Real description", m.Description)
	}
}

func TestAssigneeDoesNotCreateStakeholder(t *testing.T) {
	row := map[string]string{
		"issue key":    "CSO-403",
		"summary":      "Assignee stakeholder test",
		"status":       "Open",
		"created":      "2026-01-10T10:00:00Z",
		"assignee":     "alice@example.com",
		"reporter":     "bob@example.com",
		"owner":        "charlie@example.com",
		"commander":    "dave@example.com",
		"stakeholders": "eve@example.com",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	for _, s := range m.Stakeholders {
		if s.Email == "alice@example.com" {
			t.Error("assignee should not create stakeholder")
		}
		if s.Email == "bob@example.com" {
			t.Error("reporter should not create stakeholder")
		}
		if s.Email == "charlie@example.com" {
			t.Error("owner should not create stakeholder")
		}
		if s.Email == "dave@example.com" {
			t.Error("commander should not create stakeholder")
		}
	}

	// Only explicit stakeholder field should create stakeholder
	foundEve := false
	for _, s := range m.Stakeholders {
		if s.Email == "eve@example.com" {
			foundEve = true
		}
	}
	if !foundEve {
		t.Error("expected stakeholder from explicit stakeholders field")
	}
}

func TestTeamsLinkExtractedFromDescription(t *testing.T) {
	row := map[string]string{
		"issue key":   "CSO-407",
		"summary":     "Teams in desc",
		"status":      "Open",
		"created":     "2026-01-10T10:00:00Z",
		"description": "Join the bridge at https://teams.microsoft.com/l/meetup-join/19%3ameeting_xxx to discuss",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	found := false
	for _, b := range m.Bridges {
		if b.Provider == "teams" && strings.Contains(b.URL, "teams.microsoft.com") {
			found = true
		}
	}
	if !found {
		t.Error("expected bridge extracted from description text")
	}
}

func TestTeamsLinkDoesNotCreateImportantURL(t *testing.T) {
	row := map[string]string{
		"issue key":      "CSO-404",
		"summary":        "Teams URL filter",
		"status":         "Open",
		"created":        "2026-01-10T10:00:00Z",
		"teams_link":     "https://teams.microsoft.com/l/meetup-join/xxx",
		"external_links": "https://example.com/doc.pdf",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	for _, u := range m.URLs {
		if strings.Contains(u.URL, "teams.microsoft.com") {
			t.Error("Teams link should not appear in important_urls")
		}
	}
}

func TestJiraURLNotInImportantURLs(t *testing.T) {
	row := map[string]string{
		"issue key":      "CSO-405",
		"summary":        "Jira URL filter",
		"status":         "Open",
		"created":        "2026-01-10T10:00:00Z",
		"external_links": "https://sprinklr.atlassian.net/browse/CSO-405",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	for _, u := range m.URLs {
		if strings.Contains(u.URL, "atlassian.net") {
			t.Error("Jira URL should not appear in important_urls")
		}
	}
}

func TestExtendedDetailsOnlyExactColumns(t *testing.T) {
	row := map[string]string{
		"issue key":      "CSO-406",
		"summary":        "Exact mapping test",
		"status":         "Open",
		"created":        "2026-01-10T10:00:00Z",
		"random_field":   "should not appear",
		"another_custom": "should not appear either",
		"components":     "Kafka, Redis",
		"assignee":       "frank",
	}

	opts := MapOptions{}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	ed := m.ExtendedDetails
	if _, ok := ed["random_field"]; ok {
		t.Error("random_field should not be in extended_details")
	}
	if _, ok := ed["another_custom"]; ok {
		t.Error("another_custom should not be in extended_details")
	}
	if ed["assignee"] != "frank" {
		t.Errorf("assignee = %q; want frank", ed["assignee"])
	}
	comps := ed["components"].([]string)
	if len(comps) != 2 {
		t.Errorf("components = %d; want 2", len(comps))
	}
}

func TestCustomFieldExtendedDetails(t *testing.T) {
	row := map[string]string{
		normalizeHeader("Issue key"):                             "CSO-CUST-1",
		normalizeHeader("Custom field (Cause)"):                  "Ozontel Issue",
		normalizeHeader("Custom field (Impacted Environment/s)"): "hbl-prod",
		normalizeHeader("Custom field (Functional Solution)"):    "Restart service",
		normalizeHeader("Custom field (Region)"):                 "APAC, EMEA",
		normalizeHeader("Custom field (Customer/s)"):             "Customer A",
		normalizeHeader("Custom field (Source of Request)"):      "Monitoring alert",
	}

	opts := MapOptions{JiraBaseURL: "https://sprinklr.atlassian.net"}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	ed := m.ExtendedDetails
	if ed["causes"] == nil || len(ed["causes"].([]string)) == 0 {
		t.Errorf("causes should be populated from Custom field (Cause)")
	}
	if ed["impacted_environments"] == nil || len(ed["impacted_environments"].([]string)) == 0 {
		t.Errorf("impacted_environments should be populated from Custom field (Impacted Environment/s)")
	}
	if ed["functional_solutions"] == nil || len(ed["functional_solutions"].([]string)) == 0 {
		t.Errorf("functional_solutions should be populated from Custom field (Functional Solution)")
	}
	if ed["regions"] == nil || len(ed["regions"].([]string)) != 2 {
		t.Errorf("regions should have 2 entries from Custom field (Region)")
	}
	if ed["customers"] == nil || len(ed["customers"].([]string)) == 0 {
		t.Errorf("customers should be populated from Custom field (Customer/s)")
	}
	if ed["source_of_requests"] == nil || len(ed["source_of_requests"].([]string)) == 0 {
		t.Errorf("source_of_requests should be populated from Custom field (Source of Request)")
	}
}

func TestJiraMarkupURLExtraction(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"[Gaurav Mittal|https://teams.microsoft.com/l/meetup-join/19:test]", []string{"https://teams.microsoft.com/l/meetup-join/19:test"}},
		{"https://zoom.us/j/123456", []string{"https://zoom.us/j/123456"}},
		{"[https://zoom.us/j/123456]", []string{"https://zoom.us/j/123456"}},
		{"No URL here", nil},
	}

	for _, tc := range tests {
		got := extractJiraMarkupURLs(tc.input)
		if len(got) != len(tc.want) {
			t.Errorf("extractJiraMarkupURLs(%q) = %v; want %v", tc.input, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("extractJiraMarkupURLs(%q)[%d] = %q; want %q", tc.input, i, got[i], tc.want[i])
			}
		}
	}
}

func TestBridgeFromCustomFieldMSTeamsLink(t *testing.T) {
	row := map[string]string{
		normalizeHeader("Issue key"):                    "CSO-TEST-1",
		normalizeHeader("Custom field (MS Teams Link)"): "[Gaurav Mittal|https://teams.microsoft.com/l/meetup-join/19:test]",
	}

	opts := MapOptions{JiraBaseURL: "https://sprinklr.atlassian.net"}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if len(m.Bridges) != 1 {
		t.Fatalf("expected 1 bridge, got %d", len(m.Bridges))
	}
	b := m.Bridges[0]
	if b.Provider != "teams" {
		t.Errorf("provider = %q; want teams", b.Provider)
	}
	if !strings.Contains(b.URL, "teams.microsoft.com") {
		t.Errorf("URL should contain teams.microsoft.com, got %q", b.URL)
	}
}

func TestStakeholdersFromCustomFields(t *testing.T) {
	row := map[string]string{
		normalizeHeader("Issue key"):                         "CSO-STAKE-1",
		normalizeHeader("Custom field (Stakeholder)"):        "stakeholder@example.com",
		normalizeHeader("Custom field (Incident Commander)"): "commander@example.com",
		normalizeHeader("Custom field (Incident Scribe)"):    "scribe@example.com",
		normalizeHeader("Custom field (Responders)"):         "responder1@example.com, responder2@example.com",
	}

	opts := MapOptions{JiraBaseURL: "https://sprinklr.atlassian.net"}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if len(m.Stakeholders) != 5 {
		t.Errorf("expected 5 stakeholders, got %d: %+v", len(m.Stakeholders), m.Stakeholders)
	}
}

func TestCustomFieldURLs(t *testing.T) {
	row := map[string]string{
		normalizeHeader("Issue key"):                     "CSO-URL-1",
		normalizeHeader("Custom field (Confluence URL)"): "https://confluence.example.com/page",
		normalizeHeader("Custom field (Production URL)"): "https://app.example.com",
	}

	opts := MapOptions{JiraBaseURL: "https://sprinklr.atlassian.net"}
	m, _, errs := mapRow(row, opts)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if len(m.URLs) != 2 {
		t.Errorf("expected 2 URLs, got %d: %+v", len(m.URLs), m.URLs)
	}
}

func TestReadCSVPreservesDuplicateHeaders(t *testing.T) {
	input := `Issue key,Components,Components,Custom field (Product),Custom field (Product)
CSO-601,Voice,Channel,,Service - Care`

	rows, err := readCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("readCSV error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}

	row := rows[0]
	if row["components"] != "Voice" {
		t.Errorf("components = %q; want Voice", row["components"])
	}
	if row["components.1"] != "Channel" {
		t.Errorf("components.1 = %q; want Channel", row["components.1"])
	}
	if got := getFirst(row, "Custom field (Product)"); got != "Service - Care" {
		t.Errorf("getFirst duplicate product = %q; want Service - Care", got)
	}
}

func TestSeverityUsesCSOSeverityWithoutPriorityFallback(t *testing.T) {
	row := map[string]string{
		"issue key":               "CSO-602",
		"summary":                 "Severity test",
		"status":                  "Open",
		"created":                 "2026-01-10T10:00:00Z",
		"priority":                "Major",
		"custom field (severity)": "Sev2",
	}

	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Severity != "SEV2" {
		t.Errorf("Severity = %q; want SEV2 from Custom field (Severity)", m.Severity)
	}

	delete(row, "custom field (severity)")
	m, _, errs = mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.Severity != "SEV3" {
		t.Errorf("Severity = %q; want default SEV3 when only Priority is present", m.Severity)
	}
}

func TestExtendedDetailsDoNotUseBroadFallbackAliases(t *testing.T) {
	row := map[string]string{
		"issue key":                          "CSO-603",
		"summary":                            "Extended detail fallback test",
		"status":                             "Open",
		"created":                            "2026-01-10T10:00:00Z",
		"custom field (client)":              "Should not map",
		"custom field (root cause category)": "Should not map",
		"custom field (time to detection)":   "Should not map",
	}

	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if got := m.ExtendedDetails["customers"].([]string); len(got) != 0 {
		t.Errorf("customers = %v; want empty without Custom field (Customer/s)", got)
	}
	if got := m.ExtendedDetails["causes"].([]string); len(got) != 0 {
		t.Errorf("causes = %v; want empty without Custom field (Cause)", got)
	}
	if got := m.ExtendedDetails["mttd"].(string); got != "" {
		t.Errorf("mttd = %q; want empty without Custom field (MTTC)", got)
	}
}

func TestDescriptionLinksBecomeImportantURLs(t *testing.T) {
	row := map[string]string{
		"issue key":   "CSO-604",
		"summary":     "Description URL test",
		"status":      "Open",
		"created":     "2026-01-10T10:00:00Z",
		"description": "Docs: https://docs.example.com/runbook. Jira: https://sprinklr.atlassian.net/browse/CSO-604 Teams: https://teams.microsoft.com/l/meetup-join/abc",
	}

	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if len(m.URLs) != 1 {
		t.Fatalf("URLs = %d; want 1: %+v", len(m.URLs), m.URLs)
	}
	if m.URLs[0].URL != "https://docs.example.com/runbook" {
		t.Errorf("URL = %q; want docs link", m.URLs[0].URL)
	}
}

func TestDescriptionAndDetailsImageLinksBecomeImportantURLs(t *testing.T) {
	row := map[string]string{
		"issue key":   "CSO-607",
		"summary":     "Image URL extraction test",
		"status":      "Open",
		"created":     "2026-01-10T10:00:00Z",
		"description": "Screenshot: https://cdn.example.com/images/error.png Jira: https://sprinklr.atlassian.net/browse/CSO-607 Attachment: https://sprinklr.atlassian.net/rest/api/3/attachment/content/2395300",
		"details":     "Graph https://assets.example.com/graphs/latency.jpg Blob !blob:https://sprinklr.atlassian.net/1debce5a-da74-4e4f-9c8e-0158421b9e6a#media-blob-url=true&id=1ad5eaf4|width=250,alt=\"image.png\"! Teams https://teams.microsoft.com/l/meetup-join/abc",
		"attachment":  "09/Jan/26 5:47 PM;9d067b3f;image-20260109.png;https://sprinklr.atlassian.net/rest/api/3/attachment/content/2395301",
	}

	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	urls := make(map[string]string)
	for _, u := range m.URLs {
		if strings.Contains(u.URL, "/browse/") || strings.Contains(u.URL, "teams.microsoft.com") {
			t.Fatalf("unexpected Jira issue/Teams URL in important_urls: %+v", m.URLs)
		}
		urls[u.URL] = u.Title
	}
	if urls["https://cdn.example.com/images/error.png"] != "Description Link" {
		t.Errorf("description image URL missing or wrong title: %+v", m.URLs)
	}
	if urls["https://assets.example.com/graphs/latency.jpg"] != "Details Link" {
		t.Errorf("details image URL missing or wrong title: %+v", m.URLs)
	}
	if urls["https://sprinklr.atlassian.net/rest/api/3/attachment/content/2395300"] != "Description Link" {
		t.Errorf("description attachment URL missing or wrong title: %+v", m.URLs)
	}
	if urls["https://sprinklr.atlassian.net/rest/api/3/attachment/content/2395301"] != "Attachment Link" {
		t.Errorf("attachment URL missing or wrong title: %+v", m.URLs)
	}
	if urls["blob:https://sprinklr.atlassian.net/1debce5a-da74-4e4f-9c8e-0158421b9e6a#media-blob-url=true&id=1ad5eaf4"] != "Details Link" {
		t.Errorf("details blob image URL missing or wrong title: %+v", m.URLs)
	}
}

func TestStateTimingsUseJiraAliasesAndSort(t *testing.T) {
	row := map[string]string{
		"issue key":                         "CSO-605",
		"summary":                           "Timing alias test",
		"status":                            "Done",
		"created":                           "2026-01-10T10:00:00Z",
		"mitigated at":                      "2026-01-10T11:00:00Z",
		"resolved":                          "2026-01-10T12:00:00Z",
		"custom field (date / time closed)": "2026-01-10T14:00:00Z",
	}

	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	got := make([]string, 0, len(m.StateTimings))
	for _, timing := range m.StateTimings {
		got = append(got, timing.State)
	}
	want := []string{"investigating", "mitigating", "resolved", "closed"}
	if len(got) != len(want) {
		t.Fatalf("states = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("states = %v; want %v", got, want)
		}
	}
}

func TestReportedTimestampDoesNotCreateOpenTiming(t *testing.T) {
	row := map[string]string{
		"issue key":                           "CSO-606",
		"summary":                             "Reported timestamp test",
		"status":                              "Done",
		"created":                             "2026-01-10T10:00:00Z",
		"custom field (date / time reported)": "2026-01-10T10:15:00Z",
		"resolved":                            "2026-01-10T12:00:00Z",
	}

	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if m.State != "investigating" {
		t.Errorf("State = %q; want investigating without closed timestamp", m.State)
	}
	if m.CreatedAt == nil || m.CreatedAt.Format(time.RFC3339) != "2026-01-10T10:15:00Z" {
		t.Fatalf("CreatedAt = %v; want Date / Time Reported", m.CreatedAt)
	}

	got := make([]string, 0, len(m.StateTimings))
	for _, timing := range m.StateTimings {
		if timing.State == "open" {
			t.Fatalf("unexpected open timing: %+v", m.StateTimings)
		}
		got = append(got, timing.State)
	}
	want := []string{"investigating", "resolved"}
	if len(got) != len(want) {
		t.Fatalf("states = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("states = %v; want %v", got, want)
		}
	}
	if m.StateTimings[0].EnteredAt.Format(time.RFC3339) != "2026-01-10T10:15:00Z" {
		t.Fatalf("investigating entered_at = %s; want Date / Time Reported", m.StateTimings[0].EnteredAt.Format(time.RFC3339))
	}
}

func TestSubtaskClassification(t *testing.T) {
	cases := []struct {
		name string
		row  map[string]string
		want bool
	}{
		{name: "sub-task issue type", row: map[string]string{"issue type": "Sub-task"}, want: true},
		{name: "subtask issue type", row: map[string]string{"issue type": "Subtask"}, want: true},
		{name: "sub task issue type", row: map[string]string{"issue type": "Sub Task"}, want: true},
		{name: "parent key fallback", row: map[string]string{"parent key": "CSO-1"}, want: true},
		{name: "story parent", row: map[string]string{"issue type": "Story"}, want: false},
	}

	for _, tc := range cases {
		if got := isSubtaskRow(tc.row); got != tc.want {
			t.Errorf("%s: isSubtaskRow = %v; want %v", tc.name, got, tc.want)
		}
	}
}

func TestNormalizeActionItemStatus(t *testing.T) {
	cases := map[string]string{
		"Open":        "open",
		"To Do":       "open",
		"In Progress": "in_progress",
		"Working":     "in_progress",
		"Done":        "done",
		"Fixed":       "done",
		"Won't Fix":   "cancelled",
		"Duplicate":   "cancelled",
		"unexpected":  "open",
	}

	for input, want := range cases {
		if got := normalizeActionItemStatus(input); got != want {
			t.Errorf("normalizeActionItemStatus(%q) = %q; want %q", input, got, want)
		}
	}
}

func TestSubtaskRowCreatesActionItemFromInMemoryParent(t *testing.T) {
	db := newImportTestDB(t)
	parentID := uuid.New()
	row := map[string]string{
		"issue key":      "CSO-701",
		"issue type":     "Sub-task",
		"parent key":     "CSO-700",
		"summary":        "Follow up",
		"description":    "Do the thing",
		"assignee email": "owner@example.com",
		"status":         "In Progress",
		"created":        "2026-01-10T10:00:00Z",
		"updated":        "2026-01-10T11:00:00Z",
		"due date":       "2026-01-12",
	}

	res := processSubtaskRow(db, 2, row, ImportOptions{
		Mode:          "import",
		JiraBaseURL:   "https://sprinklr.atlassian.net",
		ImportBotUUID: uuid.New(),
	}, map[string]uuid.UUID{"CSO-700": parentID})
	if res.Result != "success" || res.ActionItemsCreated != 1 {
		t.Fatalf("result = %+v; want successful action item creation", res)
	}

	var item models.ActionItem
	if err := db.First(&item, "incident_id = ? AND external_ticket_id = ?", parentID, "CSO-701").Error; err != nil {
		t.Fatalf("action item not found: %v", err)
	}
	if item.Title != "Follow up" || item.Description != "Do the thing" || item.Assignee != "owner@example.com" {
		t.Errorf("unexpected action item fields: %+v", item)
	}
	if item.Status != "in_progress" {
		t.Errorf("Status = %q; want in_progress", item.Status)
	}
	if item.ExternalTicketURL == nil || *item.ExternalTicketURL != "https://sprinklr.atlassian.net/browse/CSO-701" {
		t.Errorf("ExternalTicketURL = %v", item.ExternalTicketURL)
	}
	if item.DueDate == nil {
		t.Error("expected due date to be set")
	}

	var incidentCount int64
	if err := db.Model(&models.Incident{}).Count(&incidentCount).Error; err != nil {
		t.Fatalf("count incidents: %v", err)
	}
	if incidentCount != 0 {
		t.Errorf("incident count = %d; want 0 from subtask processing", incidentCount)
	}
	var ticketCount int64
	if err := db.Model(&models.Ticket{}).Count(&ticketCount).Error; err != nil {
		t.Fatalf("count tickets: %v", err)
	}
	if ticketCount != 0 {
		t.Errorf("ticket count = %d; want 0 from subtask processing", ticketCount)
	}
}

func TestParentRowValidateSucceeds(t *testing.T) {
	res := processRow(nil, 2, map[string]string{
		"issue key": "CSO-706",
		"summary":   "Parent incident",
		"status":    "Open",
		"created":   "2026-01-10T10:00:00Z",
	}, ImportOptions{Mode: "validate"}, MapOptions{})
	if res.Result != "success" {
		t.Fatalf("result = %+v; want success", res)
	}
}

func TestParentRowRequiresCreated(t *testing.T) {
	res := processRow(nil, 2, map[string]string{
		"issue key": "CSO-707",
		"summary":   "Parent incident",
		"status":    "Open",
	}, ImportOptions{Mode: "validate"}, MapOptions{})
	if res.Result != "failed" {
		t.Fatalf("result = %+v; want failed", res)
	}
}

func TestSubtaskRowUsesDBTicketParentFallback(t *testing.T) {
	db := newImportTestDB(t)
	parentID := uuid.New()
	createParentIncidentAndTicket(t, db, parentID, "CSO-710")

	res := processSubtaskRow(db, 2, map[string]string{
		"issue key":  "CSO-711",
		"issue type": "Sub-task",
		"parent key": "CSO-710",
		"summary":    "DB fallback action",
	}, ImportOptions{Mode: "import", ImportBotUUID: uuid.New()}, nil)
	if res.Result != "success" || res.ActionItemsCreated != 1 {
		t.Fatalf("result = %+v; want action item via DB fallback", res)
	}
}

func TestSubtaskMissingParentSkips(t *testing.T) {
	db := newImportTestDB(t)
	res := processSubtaskRow(db, 2, map[string]string{
		"issue key":  "CSO-721",
		"issue type": "Sub-task",
		"summary":    "No parent",
	}, ImportOptions{Mode: "import"}, nil)
	if res.Result != "skipped" || len(res.Warnings) == 0 {
		t.Fatalf("result = %+v; want skipped warning", res)
	}
}

func TestSubtaskReimportUpdatesExistingActionItem(t *testing.T) {
	db := newImportTestDB(t)
	parentID := uuid.New()
	externalID := "CSO-731"
	if err := db.Create(&models.ActionItem{
		ID:               uuid.New(),
		IncidentID:       parentID,
		Title:            "Old title",
		Status:           "open",
		ExternalTicketID: strPtr(externalID),
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}).Error; err != nil {
		t.Fatalf("seed action item: %v", err)
	}

	res := processSubtaskRow(db, 2, map[string]string{
		"issue key":  externalID,
		"issue type": "Sub-task",
		"parent key": "CSO-730",
		"summary":    "New title",
		"status":     "Done",
	}, ImportOptions{Mode: "reimport", ImportBotUUID: uuid.New()}, map[string]uuid.UUID{"CSO-730": parentID})
	if res.Result != "success" || res.ActionItemsUpdated != 1 {
		t.Fatalf("result = %+v; want update", res)
	}

	var item models.ActionItem
	if err := db.First(&item, "incident_id = ? AND external_ticket_id = ?", parentID, externalID).Error; err != nil {
		t.Fatalf("action item not found: %v", err)
	}
	if item.Title != "New title" || item.Status != "done" {
		t.Errorf("item = %+v; want updated title/status", item)
	}
}

func TestSubtaskImportSkipsExistingActionItem(t *testing.T) {
	db := newImportTestDB(t)
	parentID := uuid.New()
	externalID := "CSO-741"
	if err := db.Create(&models.ActionItem{
		ID:               uuid.New(),
		IncidentID:       parentID,
		Title:            "Existing",
		Status:           "open",
		ExternalTicketID: strPtr(externalID),
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}).Error; err != nil {
		t.Fatalf("seed action item: %v", err)
	}

	res := processSubtaskRow(db, 2, map[string]string{
		"issue key":  externalID,
		"issue type": "Sub-task",
		"parent key": "CSO-740",
		"summary":    "Changed",
	}, ImportOptions{Mode: "import", ImportBotUUID: uuid.New()}, map[string]uuid.UUID{"CSO-740": parentID})
	if res.Result != "success" || res.ActionItemsSkipped != 1 {
		t.Fatalf("result = %+v; want duplicate skip", res)
	}
}

func TestImplicitFieldsDoNotCreateActionItems(t *testing.T) {
	row := map[string]string{
		"issue key":                          "CSO-750",
		"summary":                            "Parent with implicit fields",
		"status":                             "Open",
		"created":                            "2026-01-10T10:00:00Z",
		"custom field (mitigation plan)":     "Do not create action item",
		"custom field (functional solution)": "Do not create action item",
		"custom field (rca completed)":       "Yes",
		"custom field (notes)":               "No action item",
		"comment":                            "No action item",
	}
	if isSubtaskRow(row) {
		t.Fatal("parent row with implicit fields must not be classified as subtask")
	}
	m, _, errs := mapRow(row, MapOptions{})
	if len(errs) > 0 {
		t.Fatalf("unexpected map errors: %v", errs)
	}
	if m == nil {
		t.Fatal("expected mapped parent row")
	}
}

func TestRowResultMarshalOmitsInternalCounters(t *testing.T) {
	payload, err := json.Marshal(RowResult{
		RowNumber:              2,
		IssueKey:               "CSO-800",
		Result:                 "success",
		TicketsCreated:         1,
		StateTimingsCreated:    2,
		RCAsCreated:            1,
		StakeholdersCreated:    1,
		ImportantURLsCreated:   1,
		BridgesCreated:         1,
		TimelineEntriesCreated: 1,
		ActionItemsCreated:     1,
	})
	if err != nil {
		t.Fatalf("marshal row result: %v", err)
	}
	if strings.Contains(string(payload), "tickets_created") || strings.Contains(string(payload), "state_timings_created") {
		t.Fatalf("internal counters leaked into JSON: %s", payload)
	}
}

func TestImportUsesNonNilBotUUIDForAuditFields(t *testing.T) {
	db := newImportTestDB(t)
	row := map[string]string{
		"issue key":    "CSO-801",
		"summary":      "Audit owner test",
		"created":      "2026-01-10T10:00:00Z",
		"stakeholders": "owner@example.com",
	}

	res := processRow(db, 2, row, ImportOptions{Mode: "import"}, MapOptions{})
	if res.Result != "success" {
		t.Fatalf("result = %+v; want success", res)
	}

	var incident models.Incident
	if err := db.First(&incident, "display_id = ?", "CSO-801").Error; err != nil {
		t.Fatalf("incident not found: %v", err)
	}
	if incident.CreatedBy == uuid.Nil {
		t.Fatal("incident CreatedBy must not be uuid.Nil")
	}

	var stakeholder models.IncidentStakeholder
	if err := db.First(&stakeholder, "incident_id = ?", incident.ID).Error; err != nil {
		t.Fatalf("stakeholder not found: %v", err)
	}
	if stakeholder.AddedBy == "" || stakeholder.AddedBy == uuid.Nil.String() {
		t.Fatalf("stakeholder AddedBy = %q; want non-nil UUID", stakeholder.AddedBy)
	}

	actionRes := processSubtaskRow(db, 3, map[string]string{
		"issue key":  "CSO-802",
		"issue type": "Sub-task",
		"parent key": "CSO-801",
		"summary":    "Follow up",
	}, ImportOptions{Mode: "import"}, map[string]uuid.UUID{"CSO-801": incident.ID})
	if actionRes.Result != "success" {
		t.Fatalf("action result = %+v; want success", actionRes)
	}
	var item models.ActionItem
	if err := db.First(&item, "incident_id = ? AND external_ticket_id = ?", incident.ID, "CSO-802").Error; err != nil {
		t.Fatalf("action item not found: %v", err)
	}
	if item.CreatedBy == uuid.Nil || item.UpdatedBy == uuid.Nil {
		t.Fatalf("action item audit fields must not be uuid.Nil: created=%s updated=%s", item.CreatedBy, item.UpdatedBy)
	}
}

func TestImportPersistsCustomerNamesContainingCommas(t *testing.T) {
	db := newImportTestDB(t)
	row := map[string]string{
		"issue key":                   "CSO-803",
		"summary":                     "Customer comma import test",
		"created":                     "2026-01-10T10:00:00Z",
		"custom field (customer/s)":   "Acme, Inc.",
		"custom field (customer/s).1": "Globex",
	}

	res := processRow(db, 2, row, ImportOptions{Mode: "import"}, MapOptions{})
	if res.Result != "success" {
		t.Fatalf("result = %+v; want success", res)
	}

	var incident models.Incident
	if err := db.First(&incident, "display_id = ?", "CSO-803").Error; err != nil {
		t.Fatalf("incident not found: %v", err)
	}

	extendedDetails, ok := incident.Metadata["extended_details"].(map[string]interface{})
	if !ok {
		t.Fatalf("extended_details = %#v; want object", incident.Metadata["extended_details"])
	}
	rawCustomers, ok := extendedDetails["customers"].([]interface{})
	if !ok {
		t.Fatalf("customers = %#v; want array", extendedDetails["customers"])
	}
	got := make([]string, 0, len(rawCustomers))
	for _, raw := range rawCustomers {
		got = append(got, raw.(string))
	}
	want := []string{"Acme, Inc.", "Globex"}
	if !sameStrings(got, want) {
		t.Fatalf("persisted customers = %v; want %v", got, want)
	}
}

func TestReimportDeletesOnlyImportOwnedChildren(t *testing.T) {
	db := newImportTestDB(t)
	incidentID := uuid.New()
	createParentIncidentAndTicket(t, db, incidentID, "CSO-810")
	now := time.Now().UTC()
	manualMetadata := datatypes.JSONMap{"import_owned": false}

	if err := db.Create(&models.StateTiming{ID: uuid.New(), IncidentID: incidentID, State: "manual", EnteredAt: now}).Error; err != nil {
		t.Fatalf("seed manual state timing: %v", err)
	}
	importedTiming := models.StateTiming{ID: uuid.New(), IncidentID: incidentID, State: "old-import", EnteredAt: now.Add(time.Minute)}
	if err := db.Create(&importedTiming).Error; err != nil {
		t.Fatalf("seed imported state timing: %v", err)
	}
	if err := db.Create(&models.TimelineEntry{ID: uuid.New(), IncidentID: incidentID, Type: "manual", Message: "manual timeline", CreatedAt: now, UpdatedAt: now, Metadata: manualMetadata}).Error; err != nil {
		t.Fatalf("seed manual timeline: %v", err)
	}
	importedTimeline := models.TimelineEntry{ID: uuid.New(), IncidentID: incidentID, Type: "import", Message: "old import timeline", CreatedAt: now, UpdatedAt: now, Metadata: datatypes.JSONMap{"import_owned": true}}
	if err := db.Create(&importedTimeline).Error; err != nil {
		t.Fatalf("seed imported timeline: %v", err)
	}
	if err := db.Create(&models.RCA{ID: uuid.New(), IncidentID: incidentID, Content: datatypes.JSONMap{"summary": "manual rca"}, Status: "draft"}).Error; err != nil {
		t.Fatalf("seed manual rca: %v", err)
	}
	if err := db.Create(&models.IncidentStakeholder{ID: uuid.New(), IncidentID: incidentID, UserID: "manual@example.com", DisplayName: "Manual", Email: "manual@example.com", AddedBy: "human", AddedAt: now}).Error; err != nil {
		t.Fatalf("seed manual stakeholder: %v", err)
	}
	importedStakeholder := models.IncidentStakeholder{ID: uuid.New(), IncidentID: incidentID, UserID: "old@example.com", DisplayName: "Old", Email: "old@example.com", AddedBy: "bot", AddedAt: now}
	if err := db.Create(&importedStakeholder).Error; err != nil {
		t.Fatalf("seed imported stakeholder: %v", err)
	}
	if err := db.Create(&models.ImportantURL{ID: uuid.New(), IncidentID: incidentID, Title: "Manual", URL: "https://example.com/manual"}).Error; err != nil {
		t.Fatalf("seed manual url: %v", err)
	}
	importedURL := models.ImportantURL{ID: uuid.New(), IncidentID: incidentID, Title: "Old", URL: "https://example.com/old"}
	if err := db.Create(&importedURL).Error; err != nil {
		t.Fatalf("seed imported url: %v", err)
	}
	if err := db.Create(&models.Bridge{ID: uuid.New(), IncidentID: incidentID, Provider: "manual", ExternalID: "manual", URL: "https://zoom.us/j/manual", Metadata: manualMetadata}).Error; err != nil {
		t.Fatalf("seed manual bridge: %v", err)
	}
	importedBridge := models.Bridge{ID: uuid.New(), IncidentID: incidentID, Provider: "teams", ExternalID: "old", URL: "https://teams.microsoft.com/l/meetup-join/old", Metadata: datatypes.JSONMap{"import_owned": true}}
	if err := db.Create(&importedBridge).Error; err != nil {
		t.Fatalf("seed imported bridge: %v", err)
	}
	oldOwned := importOwnedChildIDs{
		BatchID:          "old-batch",
		StateTimingIDs:   []string{importedTiming.ID.String()},
		TimelineEntryIDs: []string{importedTimeline.ID.String()},
		StakeholderIDs:   []string{importedStakeholder.ID.String()},
		ImportantURLIDs:  []string{importedURL.ID.String()},
		BridgeIDs:        []string{importedBridge.ID.String()},
	}
	if err := saveImportOwnedChildIDs(db, incidentID, oldOwned); err != nil {
		t.Fatalf("seed ownership registry: %v", err)
	}

	res := processRow(db, 2, map[string]string{
		"issue key":    "CSO-810",
		"summary":      "Reimported incident",
		"created":      "2026-01-10T10:00:00Z",
		"mitigated at": "2026-01-10T10:30:00Z",
		"root cause":   "Manual RCA must remain",
		"stakeholders": "new@example.com",
		"runbook":      "https://example.com/new",
		"teams link":   "https://teams.microsoft.com/l/meetup-join/new",
	}, ImportOptions{Mode: "reimport", BatchID: "new-batch"}, MapOptions{})
	if res.Result != "success" {
		t.Fatalf("result = %+v; want success", res)
	}

	assertCount(t, db, &models.StateTiming{}, "incident_id = ? AND state = ?", []interface{}{incidentID, "manual"}, 1)
	assertCount(t, db, &models.StateTiming{}, "incident_id = ? AND state = ?", []interface{}{incidentID, "old-import"}, 0)
	assertCount(t, db, &models.StateTiming{}, "incident_id = ? AND state = ?", []interface{}{incidentID, "mitigating"}, 1)
	assertCount(t, db, &models.TimelineEntry{}, "incident_id = ? AND message = ?", []interface{}{incidentID, "manual timeline"}, 1)
	assertCount(t, db, &models.TimelineEntry{}, "incident_id = ? AND message = ?", []interface{}{incidentID, "old import timeline"}, 0)
	assertCount(t, db, &models.IncidentStakeholder{}, "incident_id = ? AND user_id = ?", []interface{}{incidentID, "manual@example.com"}, 1)
	assertCount(t, db, &models.IncidentStakeholder{}, "incident_id = ? AND user_id = ?", []interface{}{incidentID, "old@example.com"}, 0)
	assertCount(t, db, &models.IncidentStakeholder{}, "incident_id = ? AND user_id = ?", []interface{}{incidentID, "new@example.com"}, 1)
	assertCount(t, db, &models.ImportantURL{}, "incident_id = ? AND url = ?", []interface{}{incidentID, "https://example.com/manual"}, 1)
	assertCount(t, db, &models.ImportantURL{}, "incident_id = ? AND url = ?", []interface{}{incidentID, "https://example.com/old"}, 0)
	assertCount(t, db, &models.ImportantURL{}, "incident_id = ? AND url = ?", []interface{}{incidentID, "https://example.com/new"}, 1)
	assertCount(t, db, &models.Bridge{}, "incident_id = ? AND external_id = ?", []interface{}{incidentID, "manual"}, 1)
	assertCount(t, db, &models.Bridge{}, "incident_id = ? AND external_id = ?", []interface{}{incidentID, "old"}, 0)
	assertCount(t, db, &models.Bridge{}, "incident_id = ? AND external_id = ?", []interface{}{incidentID, "CSO-810"}, 1)

	var rca models.RCA
	if err := db.First(&rca, "incident_id = ?", incidentID).Error; err != nil {
		t.Fatalf("rca not found: %v", err)
	}
	if rca.Content["summary"] != "manual rca" {
		t.Fatalf("manual RCA was overwritten: %+v", rca.Content)
	}
}

func newImportTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Incident{},
		&models.Ticket{},
		&models.ActionItem{},
		&models.StateTiming{},
		&models.TimelineEntry{},
		&models.RCA{},
		&models.IncidentStakeholder{},
		&models.ImportantURL{},
		&models.Bridge{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func assertCount(t *testing.T, db *gorm.DB, model interface{}, query string, args []interface{}, want int64) {
	t.Helper()
	var got int64
	if err := db.Model(model).Where(query, args...).Count(&got).Error; err != nil {
		t.Fatalf("count %T: %v", model, err)
	}
	if got != want {
		t.Fatalf("count %T where %q = %d; want %d", model, query, got, want)
	}
}

func createParentIncidentAndTicket(t *testing.T, db *gorm.DB, incidentID uuid.UUID, issueKey string) {
	t.Helper()
	now := time.Now().UTC()
	incident := models.Incident{
		ID:           incidentID,
		DisplayID:    issueKey,
		Title:        "Parent",
		Description:  "",
		Severity:     "SEV3",
		CurrentState: "open",
		WorkflowName: "sprinklr_default",
		CreatedBy:    uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := db.Create(&incident).Error; err != nil {
		t.Fatalf("create parent incident: %v", err)
	}
	ticket := models.Ticket{
		ID:         uuid.New(),
		IncidentID: incidentID,
		PluginName: "jira",
		ExternalID: issueKey,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := db.Create(&ticket).Error; err != nil {
		t.Fatalf("create parent ticket: %v", err)
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

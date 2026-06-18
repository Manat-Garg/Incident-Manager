package importcso

import (
	"strings"
	"testing"
	"time"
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

func TestNormalizeState(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Open", "open"},
		{"In Progress", "open"},
		{"Mitigating", "open"},
		{"Resolved", "resolved"},
		{"Closed", "resolved"},
		{"Done", "resolved"},
		{"Cancelled", "cancelled"},
		{"Monitoring", "open"},
		{"Mitigated", "mitigated"},
		{"Root Caused", "root_caused"},
	}
	for _, c := range cases {
		got := normalizeState(c.in)
		if got != c.want {
			t.Errorf("normalizeState(%q) = %q; want %q", c.in, got, c.want)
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

	if m.State != "resolved" {
		t.Errorf("State = %q; want resolved", m.State)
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
		"customers": "Acme Corp",
	}
	out := normalizeExtendedDetails(input)
	got := out["customers"].([]string)
	want := []string{"Acme Corp"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Errorf("customers = %v; want %v", got, want)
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

func TestMultipleURLsInOneField(t *testing.T) {
	row := map[string]string{
		"issue key":      "CSO-503",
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
		"issue key":           "CSO-504",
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

func TestStateTimingsUseJiraAliasesAndSort(t *testing.T) {
	row := map[string]string{
		"issue key":                         "CSO-605",
		"summary":                           "Timing alias test",
		"status":                            "Done",
		"created":                           "2026-01-10T10:00:00Z",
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
	want := []string{"investigating", "resolved", "closed"}
	if len(got) != len(want) {
		t.Fatalf("states = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("states = %v; want %v", got, want)
		}
	}
}

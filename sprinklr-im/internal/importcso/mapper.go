package importcso

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MapOptions controls row mapping behavior.
type MapOptions struct {
	JiraBaseURL   string
	ImportBotUUID uuid.UUID
	BatchID       string
	DemoMode      bool
	Strict        bool
	CommentsLimit int
}

// MappedRow holds the fully mapped data for a CSV row.
type MappedRow struct {
	Raw map[string]string

	IssueKey          string
	Title             string
	Description       string
	Severity          string
	State             string
	Service           string
	Team              string
	Environment       string
	DetectedAt        *time.Time
	MitigatedAt       *time.Time
	ResolvedAt        *time.Time
	IncidentStartAt   *time.Time
	IncidentEndAt     *time.Time
	ClosedAt          *time.Time
	Assignee          string
	Reporter          string
	Cause             string
	RootCause         string
	Mitigation        string
	Prevention        string
	ImpactSummary     string
	AffectedRegions   []string
	AffectedServices  []string
	Components        []string
	MTTD              string
	MTTR              string
	MTTM              string
	CustomerImpact    bool
	SLABreach         bool
	Source            string
	ExternalTicketURL string
	CreatedAt         *time.Time
	UpdatedAt         *time.Time

	ExtendedDetails map[string]interface{}
	URLs            []URLData
	Bridges         []BridgeData
	Stakeholders    []StakeholderData
	RCA             *RCAData
	StateTimings    []StateTimingData
	TimelineEntries []TimelineEntryData
}

type URLData struct {
	Title string
	URL   string
}

type BridgeData struct {
	Provider   string
	ExternalID string
	URL        string
}

type StakeholderData struct {
	UserID      string
	DisplayName string
	Email       string
}

type RCAData struct {
	Summary           string
	RootCause         string
	Mitigation        string
	Prevention        string
	ExternalFacingRCA string
	Status            string
}

type StateTimingData struct {
	State     string
	EnteredAt time.Time
}

type TimelineEntryData struct {
	Type      string
	Message   string
	CreatedAt time.Time
}

// mapRow maps a CSV row into a MappedRow.
func mapRow(row map[string]string, opts MapOptions) (*MappedRow, []string, []string) {
	var warnings, errors []string

	issueKey := strings.TrimSpace(getFirst(row, "Issue key", "Issue Key", "Key"))
	if issueKey == "" {
		return nil, warnings, append(errors, "missing issue key")
	}

	m := &MappedRow{
		Raw: row,
	}

	m.IssueKey = issueKey
	m.Title = strings.TrimSpace(getFirst(row, "Summary", "Title", "Subject"))
	if m.Title == "" {
		m.Title = fmt.Sprintf("Incident %s", issueKey)
	}

	// Description only from exact "Description" column
	m.Description = strings.TrimSpace(getFirst(row, "Description"))
	m.Severity = normalizeSeverity(getFirst(row, "severity", "incident_severity", "Severity", "Custom field (Severity)", "Custom field (Incident Severity)"))

	// A CSO is only closed when a closed timestamp exists. Otherwise keep it
	// in the workflow initial state regardless of the Jira status text.
	closedAt, _ := parseTimestamp(getFirst(row, "closed_at", "Closed At", "Custom field (Closed At)", "Custom field (Date / Time Closed)"))
	if closedAt != nil {
		m.State = "closed"
	} else {
		m.State = "investigating"
	}

	// Service: affected_service -> product -> empty string
	affectedService := strings.TrimSpace(getFirst(row, "Affected Service", "AffectedService", "Custom field (Affected Service)"))
	product := strings.TrimSpace(getFirst(row, "Product", "Custom field (Product)"))
	m.Service = affectedService
	if m.Service == "" {
		m.Service = product
	}

	// Team: exact column only, no fallback, empty if missing
	m.Team = strings.TrimSpace(getFirst(row, "Team", "Custom field (Team)"))
	m.Environment = normalizeEnvironment(getFirst(row, "Environment", "Env", "Custom field (Environment)", "Custom field (Environment - Ops)"))
	m.Cause = normalizeCause(getFirst(row, "Cause", "Root Cause Category", "Failure Cause", "Custom field (Cause)", "Custom field (Root Cause Category)"))
	m.RootCause = strings.TrimSpace(getFirst(row, "Root Cause", "RootCause", "Custom field (Root Cause)", "Custom field (Root Cause Analysis)"))
	m.Mitigation = strings.TrimSpace(getFirst(row, "Mitigation", "Mitigation Steps", "Custom field (Mitigation Plan)"))
	m.Prevention = strings.TrimSpace(getFirst(row, "Prevention", "Prevention Steps", "Preventive Action", "Custom field (What are we doing to prevent it in future ?)"))
	m.ImpactSummary = strings.TrimSpace(getFirst(row, "Impact Summary", "Impact", "Business Impact", "Custom field (Impact Summary)", "Custom field (Customer Impact Details)"))
	m.Assignee = extractEmail(strings.TrimSpace(getFirst(row, "Assignee")))
	m.Reporter = extractEmail(strings.TrimSpace(getFirst(row, "Reporter")))

	// Timestamps
	m.DetectedAt, _ = parseTimestamp(getFirst(row, "Detected At", "DetectedAt", "Detected", "Custom field (Date / Time Reported)"))
	m.MitigatedAt, _ = parseTimestamp(getFirst(row, "Mitigated At", "MitigatedAt", "Custom field (Date / Time Contained)", "Custom field (Date / Time Remediated)"))
	m.ResolvedAt, _ = parseTimestamp(getFirst(row, "Resolved At", "ResolvedAt", "Resolved"))
	m.IncidentStartAt, _ = parseTimestamp(getFirst(row, "Incident Start", "IncidentStart", "Start Time"))
	m.IncidentEndAt, _ = parseTimestamp(getFirst(row, "Incident End", "IncidentEnd", "End Time"))
	m.CreatedAt, _ = parseTimestamp(getFirst(row, "Custom field (Date / Time Reported)", "Date / Time Reported", "Created", "Issue Created", "Created Date"))
	m.UpdatedAt, _ = parseTimestamp(getFirst(row, "Updated", "Issue Updated", "Updated Date"))
	m.ClosedAt = closedAt

	// MTD/MTTR/MTTM
	m.MTTD = computeMTTD(row, m.DetectedAt)
	if mttrStr := getFirst(row, "MTTR", "Mean Time To Resolve"); mttrStr != "" {
		if d, err := parseDuration(mttrStr); err == nil {
			m.MTTR = d
		}
	}
	if mttmStr := getFirst(row, "MTTM", "Mean Time To Mitigate"); mttmStr != "" {
		if d, err := parseDuration(mttmStr); err == nil {
			m.MTTM = d
		}
	}

	// Flags
	m.CustomerImpact = parseBoolLike(getFirst(row, "Customer Impact", "CustomerImpact", "Custom field (Customer Impact)"))
	m.SLABreach = parseBoolLike(getFirst(row, "SLA Breach", "SLABreach", "SLA Breached"))
	m.Source = normalizeSource(getFirst(row, "Source", "Origin", "Incident Source", "Custom field (Source of Request)"))

	// Lists
	m.AffectedRegions = splitList(getFirst(row, "Affected Regions", "AffectedRegions", "Regions", "Custom field (Region)", "Custom field (Customer Region)"))
	m.AffectedServices = splitList(getFirst(row, "Affected Services", "AffectedServices", "Custom field (Affected Service)", "Custom field (Affected services)"))
	m.Components = splitList(getFirst(row, "Components", "Affected Components", "Component", "Custom field (Component)", "Custom field (Affected Component)"))

	// External ticket URL
	m.ExternalTicketURL = buildJiraURL(opts.JiraBaseURL, issueKey)

	// Extended details - direct mapping from CSV columns with schema enforcement
	m.ExtendedDetails = buildExtendedDetails(row, opts)

	// Child records (no notes)
	m.URLs = buildURLs(row, opts)
	m.Bridges = buildBridges(row, opts, issueKey)
	m.Stakeholders = buildStakeholders(row, opts)
	m.RCA = buildRCA(row, opts)
	m.StateTimings = buildStateTimings(row, opts)
	m.TimelineEntries = buildTimelineEntries(row, opts)

	return m, warnings, errors
}

// buildExtendedDetails maps ONLY the exact specified CSV columns into
// metadata.extended_details. No dumping of all raw CSV fields.
func buildExtendedDetails(row map[string]string, opts MapOptions) map[string]interface{} {
	details := make(map[string]interface{})

	// String fields - direct schema key or the exact Jira export column.
	details["additional_notes"] = getFirst(row, "additional_notes", "Custom field (Notes)")
	details["assignee"] = getFirst(row, "assignee", "Assignee")
	details["assignee_email"] = getFirst(row, "assignee_email")
	details["mttd"] = getFirst(row, "mttd", "Custom field (MTTC)")

	// Array fields - direct schema key or the exact Jira export column.
	details["attachments"] = getRepeated(row, "attachments", "Attachment")
	details["causes"] = getRepeated(row, "causes", "Custom field (Cause)")
	details["components"] = getRepeated(row, "components", "Components")
	details["customers"] = getRepeated(row, "customers", "Custom field (Customer/s)")
	details["functional_solutions"] = getRepeated(row, "functional_solutions", "Custom field (Functional Solution)")
	details["impacted_environments"] = getRepeated(row, "impacted_environments", "Custom field (Impacted Environment/s)")
	details["regions"] = getRepeated(row, "regions", "Custom field (Region)")
	details["source_of_requests"] = getRepeated(row, "source_of_requests", "Custom field (Source of Request)")

	// Enforce schema: array fields must be []string, string fields must be string
	return normalizeExtendedDetails(details)
}

func buildURLs(row map[string]string, opts MapOptions) []URLData {
	var urls []URLData

	// Field -> title mapping for known URL fields (includes Jira custom field variants)
	urlFields := map[string][]string{
		"Customer Brief":         {"customer_brief_link", "Custom field (Customer Brief Link)"},
		"Production URL":         {"production_url", "Custom field (Production URL)"},
		"Runbook":                {"runbook_url", "Runbook", "Custom field (Runbook)"},
		"External Documentation": {"external_docs_url", "Custom field (Documentation Link)"},
		"External Link":          {"external_links", "external_link", "Custom field (External Links)", "Custom field (External Link)", "External Links", "External_Links"},
		"Page URL":               {"page_url", "Custom field (Page URL)"},
		"Confluence":             {"Confluence Page", "Custom field (Confluence URL)"},
		"Wiki":                   {"Wiki Page", "Custom field (Wiki Documentation Link)"},
		"Documentation":          {"Documentation"},
		"Postmortem":             {"Postmortem", "Custom field (Postmortem)"},
	}

	for title, aliases := range urlFields {
		val := strings.TrimSpace(getFirst(row, aliases...))
		if val == "" {
			continue
		}
		// A field may contain multiple URLs separated by commas/newlines
		for _, raw := range splitList(val) {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			if !isImportableURL(raw) {
				continue
			}
			if isFilteredJiraURL(raw) || isTeamsURL(raw) {
				continue
			}
			urls = append(urls, URLData{
				URL:   raw,
				Title: title,
			})
		}
	}

	// Also scan attachments field for URLs
	attachmentsVal := strings.TrimSpace(getFirst(row, "attachments", "Attachment"))
	if attachmentsVal != "" {
		for _, raw := range splitList(attachmentsVal) {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			if isImportableURL(raw) && !isFilteredJiraURL(raw) && !isTeamsURL(raw) {
				urls = append(urls, URLData{
					URL:   raw,
					Title: "Attachment Link",
				})
			}
		}
	}

	textURLFields := []struct {
		title   string
		aliases []string
	}{
		{title: "Description Link", aliases: []string{"Description"}},
		{title: "Details Link", aliases: []string{"Details"}},
	}
	for _, field := range textURLFields {
		text := getFirst(row, field.aliases...)
		for _, raw := range extractHTTPURLs(text) {
			if isFilteredJiraURL(raw) || isTeamsURL(raw) {
				continue
			}
			urls = append(urls, URLData{
				URL:   raw,
				Title: field.title,
			})
		}
	}

	return dedupeURLData(urls)
}

func extractHTTPURLs(text string) []string {
	if text == "" {
		return nil
	}
	matches := regexp.MustCompile(`(?:blob:)?https?://[^\s\]\)>,\"|!]+`).FindAllString(text, -1)
	var urls []string
	for _, match := range matches {
		match = strings.TrimRight(match, ".;:")
		if isImportableURL(match) {
			urls = append(urls, match)
		}
	}
	return urls
}

func isImportableURL(value string) bool {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "blob:http://") || strings.HasPrefix(strings.ToLower(value), "blob:https://") {
		return true
	}
	return isURL(value)
}

func isJiraURL(url string) bool {
	l := strings.ToLower(url)
	return strings.Contains(l, ".atlassian.net") || strings.Contains(l, "/browse/")
}

func isFilteredJiraURL(url string) bool {
	l := strings.ToLower(url)
	if strings.HasPrefix(l, "blob:https://") || strings.HasPrefix(l, "blob:http://") {
		return false
	}
	if strings.Contains(l, "/rest/api/") && strings.Contains(l, "/attachment/content/") {
		return false
	}
	return isJiraURL(url)
}

func isTeamsURL(url string) bool {
	l := strings.ToLower(url)
	return strings.Contains(l, "teams.microsoft.com") || strings.Contains(l, "teams.live.com")
}

func dedupeURLData(urls []URLData) []URLData {
	seen := make(map[string]struct{})
	var result []URLData
	for _, u := range urls {
		if _, ok := seen[u.URL]; !ok {
			seen[u.URL] = struct{}{}
			result = append(result, u)
		}
	}
	return result
}

func buildBridges(row map[string]string, opts MapOptions, issueKey string) []BridgeData {
	var bridges []BridgeData
	seen := make(map[string]struct{})

	addBridge := func(url, provider string) {
		url = strings.TrimSpace(url)
		if url == "" || !isURL(url) {
			return
		}
		if _, ok := seen[url]; ok {
			return
		}
		seen[url] = struct{}{}
		bridges = append(bridges, BridgeData{
			Provider:   provider,
			URL:        url,
			ExternalID: issueKey,
		})
	}

	// 1. Explicit columns
	teamsLinkRaw := strings.TrimSpace(getFirst(row, "Teams Link", "TeamsLink", "Teams_Link", "Meeting Link", "Bridge", "bridge_url", "ms_teams_link", "Custom field (MS Teams Link)"))
	for _, url := range extractJiraMarkupURLs(teamsLinkRaw) {
		addBridge(url, "teams")
	}

	zoomLinkRaw := strings.TrimSpace(getFirst(row, "Zoom Link", "ZoomLink"))
	for _, url := range extractJiraMarkupURLs(zoomLinkRaw) {
		addBridge(url, "zoom")
	}

	// 2. Scan description text for meeting URLs
	for _, field := range []string{"Description", "Details", "description", "details"} {
		text := getFirst(row, field)
		for _, token := range strings.Fields(text) {
			if !isURL(token) {
				continue
			}
			if isTeamsURL(token) {
				addBridge(token, "teams")
			} else if isZoomURL(token) {
				addBridge(token, "zoom")
			}
		}
	}

	return bridges
}

// extractJiraMarkupURLs extracts URLs from Jira wiki markup like [text|url]
// and also returns plain URLs unchanged. Handles display text containing | chars.
func extractJiraMarkupURLs(text string) []string {
	if text == "" {
		return nil
	}
	var urls []string
	// Find all [...] bracket contents
	bracketRe := regexp.MustCompile(`\[([^\]]+)\]`)
	matches := bracketRe.FindAllStringSubmatch(text, -1)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		content := m[1]
		parts := strings.Split(content, "|")
		if len(parts) >= 2 {
			// [text|url] format - take the last part as URL
			url := strings.TrimSpace(parts[len(parts)-1])
			if isURL(url) {
				urls = append(urls, url)
			}
		} else {
			// [url] format - plain URL inside brackets
			url := strings.TrimSpace(content)
			if isURL(url) {
				urls = append(urls, url)
			}
		}
	}
	// If no markup found, try plain URL
	if len(urls) == 0 && isURL(text) {
		urls = append(urls, text)
	}
	return urls
}

func isZoomURL(url string) bool {
	l := strings.ToLower(url)
	return strings.Contains(l, "zoom.us") || strings.Contains(l, "zoom.com")
}

func buildStakeholders(row map[string]string, opts MapOptions) []StakeholderData {
	var stakeholders []StakeholderData
	seen := make(map[string]struct{})

	addStakeholder := func(raw string, displayName string) {
		email := extractEmail(strings.TrimSpace(raw))
		if email == "" {
			return
		}
		key := strings.ToLower(email)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		stakeholders = append(stakeholders, StakeholderData{
			UserID:      email,
			DisplayName: displayName,
			Email:       email,
		})
	}

	// Explicit stakeholder-style fields only
	// Do NOT create stakeholders from: Assignee, assignee, assignee_email, Owner, Commander, Reporter
	stakeholderFields := []struct {
		aliases []string
		label   string
	}{
		{aliases: []string{"stakeholder", "stakeholders", "Custom field (Stakeholder)", "Custom field (Key Stakeholder)"}, label: "Stakeholder"},
		{aliases: []string{"responders", "Custom field (Responders)"}, label: "Responder"},
		{aliases: []string{"incident_commander", "Custom field (Incident Commander)", "Incident Commander"}, label: "Incident Commander"},
		{aliases: []string{"incident_scribe", "Custom field (Incident Scribe)", "Incident Scribe"}, label: "Incident Scribe"},
	}

	for _, sf := range stakeholderFields {
		vals := splitList(getFirst(row, sf.aliases...))
		for _, v := range vals {
			addStakeholder(v, sf.label)
		}
	}

	return stakeholders
}

func buildRCA(row map[string]string, opts MapOptions) *RCAData {
	rootCause := strings.TrimSpace(getFirst(row, "Root Cause", "RootCause", "Custom field (Root Cause)", "Custom field (Root Cause Analysis)", "Custom field (Root Cause Category)"))
	if rootCause == "" && !opts.DemoMode {
		return nil
	}

	rca := &RCAData{
		RootCause: rootCause,
		Status:    "draft",
	}

	if rootCause != "" {
		rca.Status = "approved"
	}

	// RCA details
	if details := getFirst(row, "RCA Details", "RCADetails", "Root Cause Analysis", "Custom field (Root Cause Analysis)"); details != "" {
		rca.Summary = details
	}
	if mitigation := getFirst(row, "Mitigation", "Mitigation Steps", "Custom field (Mitigation Plan)"); mitigation != "" {
		rca.Mitigation = mitigation
	}
	if prevention := getFirst(row, "Prevention", "Prevention Steps", "Preventive Action", "Custom field (What are we doing to prevent it in future ?)"); prevention != "" {
		rca.Prevention = prevention
	}

	// Demo mode synthesis
	if opts.DemoMode && rootCause == "" {
		rca.RootCause = "Unknown root cause (imported from legacy system)"
		rca.Status = "approved"
	}

	return rca
}

func buildStateTimings(row map[string]string, opts MapOptions) []StateTimingData {
	var timings []StateTimingData

	if reported, _ := parseTimestamp(getFirst(row, "Custom field (Date / Time Reported)", "Date / Time Reported", "Created", "Issue Created", "Created Date")); reported != nil {
		timings = append(timings, StateTimingData{
			State:     "investigating",
			EnteredAt: *reported,
		})
	}

	if mitigated, _ := parseTimestamp(getFirst(row, "Mitigated At", "MitigatedAt", "Custom field (Date / Time Contained)", "Custom field (Date / Time Remediated)")); mitigated != nil {
		timings = append(timings, StateTimingData{
			State:     "mitigated",
			EnteredAt: *mitigated,
		})
	}

	if resolved, _ := parseTimestamp(getFirst(row, "Resolved At", "ResolvedAt", "Resolved")); resolved != nil {
		timings = append(timings, StateTimingData{
			State:     "resolved",
			EnteredAt: *resolved,
		})
	}

	if closed, _ := parseTimestamp(getFirst(row, "closed_at", "Closed At", "Custom field (Closed At)", "Custom field (Date / Time Closed)")); closed != nil {
		timings = append(timings, StateTimingData{
			State:     "closed",
			EnteredAt: *closed,
		})
	}

	sort.SliceStable(timings, func(i, j int) bool {
		return timings[i].EnteredAt.Before(timings[j].EnteredAt)
	})

	return timings
}

func buildTimelineEntries(row map[string]string, opts MapOptions) []TimelineEntryData {
	var entries []TimelineEntryData

	eventTypes := []struct {
		Fields []string
		Label  string
	}{
		{[]string{"Created", "Issue Created", "Created Date"}, "Incident investigation started"},
		{[]string{"Detected At", "DetectedAt", "Detected", "Custom field (Date / Time Reported)"}, "Incident detected"},
		{[]string{"Mitigated At", "MitigatedAt", "Custom field (Date / Time Contained)", "Custom field (Date / Time Remediated)"}, "Incident mitigated"},
		{[]string{"Resolved At", "ResolvedAt", "Resolved"}, "Incident resolved"},
		{[]string{"Incident Start", "IncidentStart", "Start Time"}, "Incident started"},
		{[]string{"Incident End", "IncidentEnd", "End Time"}, "Incident ended"},
	}

	// Add import timeline entry
	entries = append(entries, TimelineEntryData{
		Type:      "import",
		Message:   fmt.Sprintf("Source issue linked: %s", getFirst(row, "Issue key", "Issue Key", "Key")),
		CreatedAt: time.Now().UTC(),
	})

	for _, et := range eventTypes {
		if ts, _ := parseTimestamp(getFirst(row, et.Fields...)); ts != nil {
			entries = append(entries, TimelineEntryData{
				Type:      "event",
				Message:   et.Label,
				CreatedAt: *ts,
			})
		}
	}

	return entries
}

func buildJiraURL(baseURL, issueKey string) string {
	baseURL = strings.TrimSuffix(baseURL, "/")
	if baseURL == "" {
		return ""
	}
	if strings.HasSuffix(baseURL, "/browse") {
		return baseURL + "/" + issueKey
	}
	return baseURL + "/browse/" + issueKey
}

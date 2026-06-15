package jira

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sprinklr/im-core/models"
)

func (j *JiraPlugin) buildContext(
	incident *models.Incident,
) map[string]any {

	now := time.Now()
	dueDate := now.AddDate(0, 0, 6)

	return map[string]any{
		// Jira-level configuration
		"project_key": j.ProjectKey,
		"issue_type":  j.IssueType,
		"priority":    mapSeverityToPriority(incident.Severity),

		// Incident data exposed to the template
		"incident": map[string]any{
			"title":       incident.Title,
			"description": incident.Description,
		},

		// Rich Jira description (ADF)
		"description_adf": buildStructuredADF(incident),

		// Dates (pre-formatted, template-safe)
		"due_date":    dueDate.Format("2006-01-02"),
		"reported_at": now.Format("2006-01-02T15:04:05.000-0700"),
	}
}

func buildADF(text string) map[string]any {
	return map[string]any{
		"type":    "doc",
		"version": 1,
		"content": []any{
			map[string]any{
				"type": "paragraph",
				"content": []any{
					map[string]any{
						"type": "text",
						"text": text,
					},
				},
			},
		},
	}
}

// mapSeverityToPriority maps incident severities to Jira priority names that are
// valid for the target project's priority scheme. The SRE project does NOT allow
// "High"/"Low" (those are global-only); its allowed set is Blocker, Critical,
// Highest, Major, Trivial, Medium, Minor.
func mapSeverityToPriority(severity string) string {
	switch severity {
	case "SEV0":
		return "Critical"
	case "SEV1":
		return "Major"
	case "SEV2":
		return "Medium"
	case "SEV3":
		return "Minor"
	default:
		return "Medium"
	}
}

// validPriorities mirrors the priorities accepted by the target Jira project's
// scheme, so we skip sending an invalid one rather than getting a 400.
var validPriorities = map[string]bool{
	"Blocker (Immediate Resolution)": true,
	"Critical":                       true,
	"Highest":                        true,
	"Major":                          true,
	"Medium":                         true,
	"Minor":                          true,
	"Trivial":                        true,
}

func isValidPriority(name string) bool {
	return validPriorities[name]
}

func buildStructuredADF(incident *models.Incident) map[string]any {
	var content []any

	content = appendADFHeading(content, "Incident Summary", 1)
	content = appendADFParagraph(content, incident.Description)

	extDetails := extractExtendedDetails(incident.Metadata)

	if len(extDetails.Customers) > 0 {
		content = appendADFHeading(content, "Affected Customers", 2)
		content = appendADFBulletList(content, extDetails.Customers)
	}

	if len(extDetails.Components) > 0 {
		content = appendADFHeading(content, "Affected Components", 2)
		content = appendADFBulletList(content, extDetails.Components)
	}

	if len(extDetails.Regions) > 0 {
		content = appendADFHeading(content, "Regions", 2)
		content = appendADFBulletList(content, extDetails.Regions)
	}

	if len(extDetails.ImpactedEnvironments) > 0 {
		content = appendADFHeading(content, "Environment", 2)
		content = appendADFBulletList(content, extDetails.ImpactedEnvironments)
	}

	if len(extDetails.SourceOfRequests) > 0 {
		content = appendADFHeading(content, "Source", 2)
		content = appendADFBulletList(content, extDetails.SourceOfRequests)
	}

	if len(extDetails.FunctionalSolutions) > 0 {
		content = appendADFHeading(content, "Functional Solutions", 2)
		content = appendADFBulletList(content, extDetails.FunctionalSolutions)
	}

	if len(extDetails.Causes) > 0 {
		content = appendADFHeading(content, "Causes", 2)
		content = appendADFBulletList(content, extDetails.Causes)
	}

	if extDetails.Assignee != "" {
		content = appendADFHeading(content, "Assignee", 2)
		content = appendADFParagraph(content, extDetails.Assignee)
	}

	if extDetails.AdditionalNotes != "" {
		content = appendADFHeading(content, "Additional Notes", 2)
		content = appendADFParagraph(content, extDetails.AdditionalNotes)
	}

	if extDetails.ResolutionSummary != "" || extDetails.RCADetails != "" || extDetails.ResolutionSteps != "" {
		content = appendADFHeading(content, "Resolution Details", 2)
		if extDetails.ResolutionSummary != "" {
			content = appendADFParagraph(content, "Summary: "+extDetails.ResolutionSummary)
		}
		if extDetails.ResolutionSteps != "" {
			content = appendADFParagraph(content, "Steps: "+extDetails.ResolutionSteps)
		}
		if extDetails.RCADetails != "" {
			content = appendADFHeading(content, "RCA Details", 3)
			content = appendADFParagraph(content, extDetails.RCADetails)
		}
	}

	if incident.Service != "" || incident.Team != "" {
		content = appendADFHeading(content, "Ownership", 2)
		ownership := ""
		if incident.Service != "" {
			ownership += "Service: " + incident.Service
		}
		if incident.Team != "" {
			if ownership != "" {
				ownership += "\n"
			}
			ownership += "Team: " + incident.Team
		}
		content = appendADFParagraph(content, ownership)
	}

	if incident.Severity != "" {
		content = appendADFHeading(content, "Severity", 2)
		content = appendADFParagraph(content, fmt.Sprintf("%s (Jira Priority: %s)", incident.Severity, mapSeverityToPriority(incident.Severity)))
	}

	urls := extractStringArray(incident.Metadata, "important_urls")
	if len(urls) > 0 {
		content = appendADFHeading(content, "Important URLs", 2)
		content = appendADFBulletList(content, urls)
	}

	notes := extractStringArray(incident.Metadata, "notes")
	if len(notes) > 0 {
		content = appendADFHeading(content, "Notes", 2)
		content = appendADFBulletList(content, notes)
	}

	attachments := extractAttachments(incident.Metadata)
	if len(attachments) > 0 {
		content = appendADFHeading(content, "Attachments", 2)
		content = appendADFBulletList(content, attachments)
	}

	return map[string]any{
		"type":    "doc",
		"version": 1,
		"content": content,
	}
}

type extendedDetails struct {
	Assignee              string
	AssigneeEmail         string
	FunctionalSolutions   []string
	Causes                []string
	Customers             []string
	ImpactedEnvironments  []string
	Regions               []string
	SourceOfRequests      []string
	Components            []string
	AdditionalNotes       string
	ResolutionSummary     string
	RCADetails            string
	ResolutionSteps       string
}

func extractExtendedDetails(metadata map[string]interface{}) extendedDetails {
	var details extendedDetails

	if metadata == nil {
		return details
	}

	raw, ok := metadata["extended_details"]
	if !ok {
		return details
	}

	extMap, ok := raw.(map[string]interface{})
	if !ok {
		return details
	}

	details.Assignee = extractString(extMap, "assignee")
	details.AssigneeEmail = extractString(extMap, "assignee_email")
	details.FunctionalSolutions = extractStringArray(extMap, "functional_solutions")
	details.Causes = extractStringArray(extMap, "causes")
	details.Customers = extractStringArray(extMap, "customers")
	details.ImpactedEnvironments = extractStringArray(extMap, "impacted_environments")
	details.Regions = extractStringArray(extMap, "regions")
	details.SourceOfRequests = extractStringArray(extMap, "source_of_requests")
	details.Components = extractStringArray(extMap, "components")
	details.AdditionalNotes = extractString(extMap, "additional_notes")
	details.ResolutionSummary = extractString(extMap, "resolution_summary")
	details.RCADetails = extractString(extMap, "rca_details")
	details.ResolutionSteps = extractString(extMap, "resolution_steps")

	return details
}

func extractString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

func extractStringArray(m map[string]interface{}, key string) []string {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok {
		return nil
	}
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	var result []string
	for _, item := range arr {
		if s, ok := item.(string); ok && s != "" {
			result = append(result, s)
		}
	}
	return result
}

func extractAttachments(metadata map[string]interface{}) []string {
	if metadata == nil {
		return nil
	}

	v, ok := metadata["attachments"]
	if !ok {
		return nil
	}

	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}

	var result []string
	for _, item := range arr {
		f, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := f["name"].(string)
		url, _ := f["url"].(string)
		if name != "" && url != "" {
			result = append(result, fmt.Sprintf("%s (%s)", name, url))
		} else if url != "" {
			result = append(result, url)
		}
	}
	return result
}

func appendADFHeading(content []any, text string, level int) []any {
	return append(content, map[string]any{
		"type": "heading",
		"attrs": map[string]any{
			"level": level,
		},
		"content": []any{
			map[string]any{
				"type": "text",
				"text": text,
			},
		},
	})
}

func appendADFParagraph(content []any, text string) []any {
	return append(content, map[string]any{
		"type": "paragraph",
		"content": []any{
			map[string]any{
				"type": "text",
				"text": text,
			},
		},
	})
}

func appendADFBulletList(content []any, items []string) []any {
	if len(items) == 0 {
		return content
	}

	var listItems []any
	for _, item := range items {
		listItems = append(listItems, map[string]any{
			"type": "listItem",
			"content": []any{
				map[string]any{
					"type": "paragraph",
					"content": []any{
						map[string]any{
							"type": "text",
							"text": item,
						},
					},
				},
			},
		})
	}

	return append(content, map[string]any{
		"type":    "bulletList",
		"content": listItems,
	})
}

func buildLabels(incident *models.Incident) []string {
	var labels []string

	if incident.Service != "" {
		labels = append(labels, "service-"+normalizeLabel(incident.Service))
	}

	if incident.Team != "" {
		labels = append(labels, "team-"+normalizeLabel(incident.Team))
	}

	if incident.Severity != "" {
		labels = append(labels, "severity-"+normalizeLabel(incident.Severity))
	}

	if len(labels) == 0 {
		return nil
	}

	return labels
}

func normalizeLabel(value string) string {
	label := strings.ToLower(value)
	label = strings.ReplaceAll(label, " ", "-")
	label = strings.ReplaceAll(label, "_", "-")
	invalidChars := regexp.MustCompile(`[^a-z0-9-]`)
	label = invalidChars.ReplaceAllString(label, "")
	label = strings.Trim(label, "-")
	return label
}

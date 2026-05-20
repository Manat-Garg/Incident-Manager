package jira

import (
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
		"priority":    "Medium",

		// Incident data exposed to the template
		"incident": map[string]any{
			"title":       incident.Title,
			"description": incident.Description,
		},

		// Rich Jira description (ADF)
		// Can be used directly with: {{ toJson .description_adf }}
		"description_adf": buildADF(incident.Description),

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

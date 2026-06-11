package jira

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

//go:embed org_default.yaml
var defaultTemplate []byte

type JiraPlugin struct {
	BaseURL    string
	Email      string
	APIToken   string
	ProjectKey string
	IssueType  string // e.g. "Task" / "Incident"

	DB     *gorm.DB
	client *Client
}

func NewJiraPlugin(db *gorm.DB) (*JiraPlugin, error) {
	baseURL := os.Getenv("JIRA_BASE_URL")
	email := os.Getenv("JIRA_EMAIL")
	token := os.Getenv("JIRA_API_TOKEN")
	projectKey := os.Getenv("JIRA_PROJECT_KEY")
	issueType := os.Getenv("JIRA_ISSUE_TYPE")

	// Basic validation — fail fast
	missing := []string{}
	if baseURL == "" {
		missing = append(missing, "JIRA_BASE_URL")
	}
	if email == "" {
		missing = append(missing, "JIRA_EMAIL")
	}
	if token == "" {
		missing = append(missing, "JIRA_API_TOKEN")
	}
	if projectKey == "" {
		missing = append(missing, "JIRA_PROJECT_KEY")
	}
	if issueType == "" {
		issueType = "Task" // safe default
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf(
			"jira plugin: missing required env vars: %v",
			missing,
		)
	}

	plugin := &JiraPlugin{
		BaseURL:    baseURL,
		Email:      email,
		APIToken:   token,
		ProjectKey: projectKey,
		IssueType:  issueType,
		DB:         db,
	}

	// Eager client initialization
	plugin.client = newClient(
		plugin.BaseURL,
		plugin.Email,
		plugin.APIToken,
	)

	return plugin, nil
}

func (j *JiraPlugin) Name() string {
	return "jira"
}

func (j *JiraPlugin) OnCreated(
	ctx context.Context,
	incident *models.Incident,
) error {

	payload, err := j.buildPayloadFromTemplate(incident, defaultTemplate)
	if err != nil {
		return err
	}

	slog.Info("Template Payload: ", "Info", payload)

	var resp struct {
		Key string `json:"key"`
	}

	if err := j.client.post(ctx, "/rest/api/3/issue", payload, &resp); err != nil {
		return err
	}

	browseURL := fmt.Sprintf("%s/browse/%s", j.BaseURL, resp.Key)

	external := models.Ticket{
		ID:          uuid.New(),
		IncidentID:  incident.ID,
		PluginName:  j.Name(),
		ExternalID:  resp.Key,
		ExternalURL: browseURL,
	}

	incident.Tickets = append(incident.Tickets, external)

	slog.Info("Jira ticket created", "ticket", external)

	return j.DB.
		Model(incident).
		Association("Tickets").
		Append(&external)
}

func (j *JiraPlugin) OnUpdated(
	ctx context.Context,
	incident *models.Incident,
) error {

	// - FIX: select correct Jira ticket by plugin name
	var ticket *models.Ticket
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			ticket = &incident.Tickets[i]
			break
		}
	}

	if ticket == nil {
		return fmt.Errorf("no jira ticket found")
	}

	issueKey := ticket.ExternalID

	// - Build detailed description
	descriptionText := incident.Description

	// - Append metadata safely
	if incident.Metadata != nil {

		if urls, ok := incident.Metadata["important_urls"]; ok {
			descriptionText += "\n\nImportant URLs:\n"
			if arr, ok := urls.([]interface{}); ok {
				for _, u := range arr {
					descriptionText += fmt.Sprintf("- %v\n", u)
				}
			}
		}

		if notes, ok := incident.Metadata["notes"]; ok {
			descriptionText += "\n\nNotes:\n"
			descriptionText += fmt.Sprintf("%v\n", notes)
		}

		if attachments, ok := incident.Metadata["attachments"]; ok {
			descriptionText += "\n\nAttachments:\n"
			if arr, ok := attachments.([]interface{}); ok {
				for _, file := range arr {
					if f, ok := file.(map[string]interface{}); ok {
						descriptionText += fmt.Sprintf("- %v (%v)\n",
							f["name"], f["url"])
					}
				}
			}
		}
	}

	fields := map[string]interface{}{
		"summary":     incident.Title,
		"description": buildADF(descriptionText),
	}

	payload := map[string]interface{}{
		"fields": fields,
	}

	slog.Info("jira update triggered",
		"issue", issueKey,
	)

	err := j.client.put(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s", issueKey),
		payload,
	)
	if err != nil {
		slog.Error("jira update failed",
			"issue", issueKey,
			"error", err,
		)
		return err
	}

	slog.Info("jira update completed", "issue", issueKey)

	return nil
}

func (j *JiraPlugin) OnTransitioned(
	ctx context.Context,
	incident *models.Incident,
	from string,
	to string,
) error {

	// - Skip if no change
	if from == to {
		slog.Info("jira transition skipped (same state)",
			"from", from,
			"to", to,
		)
		return nil
	}

	// - FIX: select correct Jira ticket by plugin name
	var ticket *models.Ticket
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			ticket = &incident.Tickets[i]
			break
		}
	}

	if ticket == nil {
		return fmt.Errorf("jira transition: no ticket found for incident %s", incident.ID)
	}

	issueKey := ticket.ExternalID

	// - Workflow config safety
	wf := config.GetWorkflow()
	if wf == nil {
		return fmt.Errorf("workflow config not loaded")
	}

	target := wf.TicketStatusMapping[to]

	if target == "" {
		return fmt.Errorf("no mapping found for state: %s", to)
	}

	slog.Info("jira transition requested",
		"issue", issueKey,
		"internal_from", from,
		"internal_to", to,
		"mapped_target", target,
	)

	// - Fetch transitions
	var resp struct {
		Transitions []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			To   struct {
				Name string `json:"name"`
			} `json:"to"`
		} `json:"transitions"`
	}

	err := j.client.get(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s/transitions", issueKey),
		&resp,
	)
	if err != nil {
		slog.Error("failed to fetch jira transitions",
			"issue", issueKey,
			"error", err,
		)
		return err
	}

	// - Find transition
	var transitionID string
	for _, tr := range resp.Transitions {
		if tr.To.Name == target {
			transitionID = tr.ID
			break
		}
	}

	// - - CRITICAL FIX: SOFT FAIL INSTEAD OF HARD FAIL
	if transitionID == "" {
		slog.Warn("jira transition not found — soft fail",
			"issue", issueKey,
			"target", target,
		)
		return nil
	}

	slog.Info("jira transition executing",
		"issue", issueKey,
		"transition_id", transitionID,
	)

	err = j.client.post(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s/transitions", issueKey),
		map[string]interface{}{
			"transition": map[string]string{
				"id": transitionID,
			},
		},
		nil,
	)

	if err != nil {
		slog.Error("jira transition failed",
			"issue", issueKey,
			"error", err,
		)
		return fmt.Errorf("jira transition failed: %w", err)
	}

	slog.Info("jira transition successful",
		"issue", issueKey,
		"to", target,
	)

	// - FIX: Persist state timings to database
	if incident.StateTimings == nil {
		incident.StateTimings = datatypes.JSONMap{}
	}

	incident.StateTimings[to] = time.Now()

	// - SAVE: Persist incident with updated state timings
	if err := j.DB.Model(incident).Update("state_timings", incident.StateTimings).Error; err != nil {
		slog.Error("failed to persist state timings",
			"issue", issueKey,
			"error", err,
		)
		return fmt.Errorf("failed to persist state timings: %w", err)
	}

	return nil
}

func (j *JiraPlugin) OnTimelineEntry(
	ctx context.Context,
	incident *models.Incident,
	entry *models.TimelineEntry,
) error {
	return nil
}

func (j *JiraPlugin) OnActionItemCreated(
	ctx context.Context,
	incident *models.Incident,
	item *models.ActionItem,
) error {
	return nil
}

func (j *JiraPlugin) FetchComments(
	ctx context.Context,
	incident *models.Incident,
) ([]models.ContextEvent, error) {

	//find Jira ticket
	var ticket *models.Ticket
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			ticket = &incident.Tickets[i]
			break
		}
	}

	if ticket == nil {
		return nil, fmt.Errorf("no jira ticket found")
	}

	comments, err := j.client.GetIssueComments(ctx, ticket.ExternalID)
	if err != nil {
		return nil, err
	}

	events := make([]models.ContextEvent, 0, len(comments))

	for _, cmt := range comments {

		body, _ := cmt["body"].(map[string]interface{})
		content := ""

		// Extract ADF text (simplified)
		if body != nil {
			if arr, ok := body["content"].([]interface{}); ok {
				for _, blk := range arr {
					if block, ok := blk.(map[string]interface{}); ok {
						if inner, ok := block["content"].([]interface{}); ok {
							for _, txt := range inner {
								if t, ok := txt.(map[string]interface{}); ok {
									if text, ok := t["text"].(string); ok {
										content += text
									}
								}
							}
						}
					}
				}
			}
		}

		createdStr, ok := cmt["created"].(string)
		var created time.Time

		if ok {
			t, err := time.Parse(time.RFC3339, createdStr)
			if err == nil {
				created = t
			} else {
				created = time.Now()
			}
		} else {
			created = time.Now()
		}

		//CLEAN AUTHOR (ONLY displayName)
		authorName := ""
		if author, ok := cmt["author"].(map[string]interface{}); ok {
			if name, ok := author["displayName"].(string); ok {
				authorName = name
			}
		}
		event := models.ContextEvent{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Source:     "jira",
			SourceID:   fmt.Sprintf("%v", cmt["id"]),
			EventType:  "comment",
			Text:       content,
			Author:     authorName,
			OccurredAt: created,
			IngestedAt: time.Now(),
		}

		events = append(events, event)
	}

	return events, nil
}

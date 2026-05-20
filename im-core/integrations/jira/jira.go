package jira

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"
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

func (j *JiraPlugin) OnTransitioned(
	ctx context.Context,
	incident *models.Incident,
	from string,
	to string,
) error {

	if from == to {
		return nil
	}

	// Resolve mapped Jira status
	mappedTo, ok := config.GetWorkflow().TicketStatusMapping[to]
	if !ok || mappedTo == "" {
		return fmt.Errorf(
			"jira: no ticket status mapping configured for workflow state %q",
			to,
		)
	}

	// 1. Find Jira ticket for this incident
	var ticket *models.Ticket
	for _, t := range incident.Tickets {
		if t.PluginName == j.Name() {
			ticket = &t
			break
		}
	}

	if ticket == nil {
		slog.Warn(
			"jira transition skipped: no jira ticket found",
			"incident_id", incident.ID,
		)
		return nil
	}

	issueKey := ticket.ExternalID

	slog.Info(
		"jira transition requested",
		"issue", issueKey,
		"from", from,
		"to", mappedTo,
	)

	// 2. Fetch available transitions
	var transitionsResp struct {
		Transitions []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			To   struct {
				Name string `json:"name"`
			} `json:"to"`
		} `json:"transitions"`
	}

	if err := j.client.get(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s/transitions", issueKey),
		&transitionsResp,
	); err != nil {
		return fmt.Errorf("jira: failed to fetch transitions: %w", err)
	}

	// 3. Resolve transition ID for target status
	var transitionID string
	for _, tr := range transitionsResp.Transitions {
		if tr.To.Name == mappedTo {
			transitionID = tr.ID
			break
		}
	}

	if transitionID == "" {
		slog.Warn(
			"jira transition not found for status",
			"issue", issueKey,
			"target_status", mappedTo,
		)
		return nil // soft-fail: Jira workflow mismatch should not block IM workflow
	}

	// 4. Execute transition
	payload := map[string]interface{}{
		"transition": map[string]string{
			"id": transitionID,
		},
	}

	if err := j.client.post(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s/transitions", issueKey),
		payload,
		nil,
	); err != nil {
		return fmt.Errorf("jira: failed to transition issue: %w", err)
	}

	slog.Info(
		"jira issue transitioned",
		"issue", issueKey,
		"to", mappedTo,
	)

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

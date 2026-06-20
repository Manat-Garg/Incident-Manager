package jira

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"strings"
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
	BaseURL          string
	Email            string
	APIToken         string
	ProjectKey       string
	IssueType        string // e.g. "Task" / "Incident"
	SubTaskIssueType string // e.g. "Sub-task" (project/locale dependent)

	DB     *gorm.DB
	client *Client
}

func NewJiraPlugin(db *gorm.DB) (*JiraPlugin, error) {
	baseURL := os.Getenv("JIRA_BASE_URL")
	email := os.Getenv("JIRA_EMAIL")
	token := os.Getenv("JIRA_API_TOKEN")
	projectKey := os.Getenv("JIRA_PROJECT_KEY")
	issueType := os.Getenv("JIRA_ISSUE_TYPE")
	subTaskIssueType := os.Getenv("JIRA_SUBTASK_ISSUE_TYPE")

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
		issueType = "Story" // default issue type for incidents
	}
	if subTaskIssueType == "" {
		subTaskIssueType = "Sub-task" // default subtask issue type (project/locale dependent)
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf(
			"jira plugin: missing required env vars: %v",
			missing,
		)
	}

	plugin := &JiraPlugin{
		BaseURL:          baseURL,
		Email:            email,
		APIToken:         token,
		ProjectKey:       projectKey,
		IssueType:        issueType,
		SubTaskIssueType: subTaskIssueType,
		DB:               db,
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

	fields := map[string]interface{}{
		"summary":     incident.Title,
		"description": buildStructuredADF(incident),
	}

	priorityName := mapSeverityToPriority(incident.Severity)
	if isValidPriority(priorityName) {
		fields["priority"] = map[string]interface{}{
			"name": priorityName,
		}
	} else {
		slog.Warn("jira update: skipping priority sync — unknown priority name",
			"issue", issueKey,
			"severity", incident.Severity,
			"mapped_priority", priorityName,
		)
	}

	labels := buildLabels(incident)
	if labels != nil {
		fields["labels"] = labels
	}

	// Sync the incident assignee into the Jira Assignee field (sidebar), not just
	// the description body. Jira needs an accountId, so resolve it from the
	// assignee's email. Skip silently if no email or no matching Jira user.
	extDetails := extractExtendedDetails(incident.Metadata)
	if extDetails.AssigneeEmail != "" {
		accountID, lookupErr := j.client.findAccountIDByEmail(ctx, extDetails.AssigneeEmail)
		if lookupErr != nil {
			slog.Warn("jira update: assignee lookup failed — leaving assignee unchanged",
				"issue", issueKey, "email", extDetails.AssigneeEmail, "error", lookupErr)
		} else if accountID != "" {
			fields["assignee"] = map[string]interface{}{"accountId": accountID}
		} else {
			slog.Warn("jira update: no Jira user found for assignee email",
				"issue", issueKey, "email", extDetails.AssigneeEmail)
		}
	}

	payload := map[string]interface{}{
		"fields": fields,
	}

	slog.Info("jira update triggered",
		"issue", issueKey,
		"priority", priorityName,
		"labels", labels,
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

// resolveAssigneeField builds the Jira "assignee" field value for an action
// item. The action item's assignee is stored as an email (as selected in the
// UI), and Jira requires an accountId, so we resolve it. Returns nil when the
// assignee is empty or cannot be resolved, so the caller omits the field rather
// than failing the whole sync.
func (j *JiraPlugin) resolveAssigneeField(ctx context.Context, assignee string) map[string]interface{} {
	assignee = strings.TrimSpace(assignee)
	if assignee == "" {
		return nil
	}
	if strings.Contains(assignee, "@") {
		accountID, err := j.client.findAccountIDByEmail(ctx, assignee)
		if err != nil || accountID == "" {
			slog.Warn("jira action item: assignee lookup failed — leaving unassigned",
				"assignee", assignee, "error", err)
			return nil
		}
		return map[string]interface{}{"accountId": accountID}
	}
	// Fallback: treat the value as an accountId already.
	return map[string]interface{}{"accountId": assignee}
}

func (j *JiraPlugin) OnActionItemCreated(
	ctx context.Context,
	incident *models.Incident,
	item *models.ActionItem,
) error {

	var ticket *models.Ticket
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			ticket = &incident.Tickets[i]
			break
		}
	}

	if ticket == nil {
		return fmt.Errorf("jira subtask: no parent ticket found for incident %s", incident.ID)
	}

	parentKey := ticket.ExternalID

	fields := map[string]interface{}{
		"project": map[string]string{
			"key": j.ProjectKey,
		},
		"summary":     item.Title,
		"description": buildADF(item.Description),
		"issuetype": map[string]string{
			"name": j.SubTaskIssueType,
		},
		"parent": map[string]string{
			"key": parentKey,
		},
	}

	// Link the action item's assignee to the Jira subtask's assignee.
	if asg := j.resolveAssigneeField(ctx, item.Assignee); asg != nil {
		fields["assignee"] = asg
	}

	payload := map[string]interface{}{
		"fields": fields,
	}

	var resp struct {
		Key string `json:"key"`
	}

	if err := j.client.post(ctx, "/rest/api/3/issue", payload, &resp); err != nil {
		return err
	}

	browseURL := fmt.Sprintf("%s/browse/%s", j.BaseURL, resp.Key)

	updates := map[string]interface{}{
		"external_ticket_id":  resp.Key,
		"external_ticket_url": browseURL,
		"updated_at":          time.Now(),
	}

	slog.Info("jira subtask created",
		"action_item_id", item.ID,
		"parent_issue", parentKey,
		"subtask_issue", resp.Key,
	)

	return j.DB.Model(item).Updates(updates).Error
}

func (j *JiraPlugin) OnActionItemUpdated(
	ctx context.Context,
	incident *models.Incident,
	item *models.ActionItem,
) error {

	if item.ExternalTicketID == nil || *item.ExternalTicketID == "" {
		slog.Debug("jira action item update skipped — no linked Jira issue",
			"action_item_id", item.ID,
		)
		return nil
	}

	issueKey := *item.ExternalTicketID

	fields := map[string]interface{}{
		"summary":     item.Title,
		"description": buildADF(item.Description),
	}

	if asg := j.resolveAssigneeField(ctx, item.Assignee); asg != nil {
		fields["assignee"] = asg
	}

	if item.DueDate != nil {
		fields["duedate"] = item.DueDate.Format("2006-01-02")
	}

	payload := map[string]interface{}{
		"fields": fields,
	}

	slog.Info("jira action item update triggered",
		"issue", issueKey,
		"action_item_id", item.ID,
	)

	err := j.client.put(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s", issueKey),
		payload,
	)
	if err != nil {
		slog.Error("jira action item update failed",
			"issue", issueKey,
			"action_item_id", item.ID,
			"error", err,
		)
		return err
	}

	slog.Info("jira action item update completed",
		"issue", issueKey,
		"action_item_id", item.ID,
	)

	return nil
}

func (j *JiraPlugin) OnNoteCreated(
	ctx context.Context,
	incident *models.Incident,
	note *models.Note,
) error {

	var ticket *models.Ticket
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			ticket = &incident.Tickets[i]
			break
		}
	}

	if ticket == nil {
		return fmt.Errorf("jira note: no parent ticket found for incident %s", incident.ID)
	}

	issueKey := ticket.ExternalID

	commentADF := buildNoteCommentADF(note)

	slog.Info("jira note comment requested",
		"issue", issueKey,
		"note_id", note.ID,
		"author", note.Author,
	)

	err := j.client.createComment(ctx, issueKey, commentADF)
	if err != nil {
		slog.Error("jira note comment failed",
			"issue", issueKey,
			"note_id", note.ID,
			"error", err,
		)
		return err
	}

	slog.Info("jira note comment created",
		"issue", issueKey,
		"note_id", note.ID,
	)

	return nil
}

func (j *JiraPlugin) FetchComments(
	ctx context.Context,
	incident *models.Incident,
) ([]models.ContextEvent, error) {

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

func (j *JiraPlugin) OnRCAApproved(
	ctx context.Context,
	incident *models.Incident,
	rca *models.RCA,
) error {

	var ticket *models.Ticket
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			ticket = &incident.Tickets[i]
			break
		}
	}

	if ticket == nil {
		return fmt.Errorf("jira RCA: no parent ticket found for incident %s", incident.ID)
	}

	issueKey := ticket.ExternalID

	commentADF := buildRCACommentADF(incident, rca)

	slog.Info("jira RCA comment requested",
		"issue", issueKey,
		"incident_id", incident.ID,
		"rca_id", rca.ID,
	)

	err := j.client.createComment(ctx, issueKey, commentADF)
	if err != nil {
		slog.Error("jira RCA comment failed",
			"issue", issueKey,
			"incident_id", incident.ID,
			"rca_id", rca.ID,
			"error", err,
		)
		return err
	}

	slog.Info("jira RCA comment created",
		"issue", issueKey,
		"incident_id", incident.ID,
		"rca_id", rca.ID,
	)

	return nil
}

func buildRCACommentADF(incident *models.Incident, rca *models.RCA) map[string]interface{} {
	var content []interface{}

	// Header
	header := fmt.Sprintf("RCA Approved — %s", incident.DisplayID)
	if incident.Title != "" {
		header = fmt.Sprintf("RCA Approved — %s: %s", incident.DisplayID, incident.Title)
	}
	content = appendADFCommentParagraph(content, header)

	// Approved by
	if rca.ApprovedBy != "" {
		content = appendADFCommentParagraph(content, fmt.Sprintf("RCA approved by: %s", rca.ApprovedBy))
	}
	if rca.ApprovedAt != nil {
		content = appendADFCommentParagraph(content, fmt.Sprintf("Approved at: %s", rca.ApprovedAt.Format("2006-01-02 15:04:05 MST")))
	}

	// Separator
	content = append(content, map[string]interface{}{
		"type": "paragraph",
		"content": []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": "---",
			},
		},
	})

	// RCA content
	summary := rca.ContentSummary()
	if summary != "" {
		content = appendADFCommentParagraph(content, fmt.Sprintf("Summary: %s", summary))
	}

	description := rca.ContentDescription()
	if description != "" {
		content = appendADFCommentParagraph(content, fmt.Sprintf("Description: %s", description))
	}

	return map[string]interface{}{
		"type":    "doc",
		"version": 1,
		"content": content,
	}
}

func buildNoteCommentADF(note *models.Note) map[string]interface{} {
	var content []interface{}

	if note.AuthorDisplayName != "" {
		authorText := note.AuthorDisplayName
		if note.AuthorEmail != "" {
			authorText = fmt.Sprintf("%s (%s)", note.AuthorDisplayName, note.AuthorEmail)
		}
		content = appendADFCommentParagraph(content, authorText)
	} else if note.AuthorEmail != "" {
		content = appendADFCommentParagraph(content, note.AuthorEmail)
	} else if note.Author != "" {
		content = appendADFCommentParagraph(content, note.Author)
	}

	lines := splitNoteLines(note.Text)
	for _, line := range lines {
		content = appendADFCommentParagraph(content, line)
	}

	return map[string]interface{}{
		"type":    "doc",
		"version": 1,
		"content": content,
	}
}

func appendADFCommentParagraph(content []interface{}, text string) []interface{} {
	return append(content, map[string]interface{}{
		"type": "paragraph",
		"content": []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": text,
			},
		},
	})
}

// findJiraTicket returns the incident's Jira ticket, or nil.
func (j *JiraPlugin) findJiraTicket(incident *models.Incident) *models.Ticket {
	for i := range incident.Tickets {
		if incident.Tickets[i].PluginName == j.Name() {
			return &incident.Tickets[i]
		}
	}
	return nil
}

// OnRCALevelApproved posts a Jira comment for an INTERMEDIATE (non-highest)
// level approval. The level number is never shown.
//   - Normal approval → a short note naming who approved.
//   - First approval after an RCA edit (wasEdited) → the full edited RCA, headed
//     "Edited RCA — Approval Pending" (if a higher level still follows) or
//     "Edited RCA" (if it is currently the last level).
func (j *JiraPlugin) OnRCALevelApproved(
	ctx context.Context,
	incident *models.Incident,
	rca *models.RCA,
	approverName, approverEmail string,
	wasEdited, hasNextLevel bool,
) error {
	ticket := j.findJiraTicket(incident)
	if ticket == nil {
		return fmt.Errorf("jira RCA level: no parent ticket found for incident %s", incident.ID)
	}

	approver := approverName
	if approver == "" {
		approver = approverEmail
	} else if approverEmail != "" {
		approver = fmt.Sprintf("%s (%s)", approverName, approverEmail)
	}

	var adf map[string]interface{}
	if wasEdited {
		heading := "Edited RCA"
		if hasNextLevel {
			heading = "Edited RCA — Approval Pending"
		}
		adf = buildRCABodyADF(heading, incident, rca, approver)
	} else {
		// Plain approver note (no level number, no RCA body).
		var content []interface{}
		content = appendADFCommentParagraph(content, fmt.Sprintf("RCA approved by: %s", approver))
		adf = map[string]interface{}{"type": "doc", "version": 1, "content": content}
	}

	return j.client.createComment(ctx, ticket.ExternalID, adf)
}

// OnRCAFinalApproved posts the "Final RCA" comment (full RCA + highest-level
// approver), called when the incident is closed.
func (j *JiraPlugin) OnRCAFinalApproved(
	ctx context.Context,
	incident *models.Incident,
	rca *models.RCA,
) error {
	ticket := j.findJiraTicket(incident)
	if ticket == nil {
		return fmt.Errorf("jira RCA final: no parent ticket found for incident %s", incident.ID)
	}
	approver := rca.ApprovedByName
	if approver == "" {
		approver = rca.ApprovedBy
	} else if rca.ApprovedBy != "" {
		approver = fmt.Sprintf("%s (%s)", rca.ApprovedByName, rca.ApprovedBy)
	}
	adf := buildRCABodyADF("Final RCA", incident, rca, approver)
	return j.client.createComment(ctx, ticket.ExternalID, adf)
}

// buildRCABodyADF builds an ADF comment with a heading, the approver line, and
// the full RCA summary/description.
func buildRCABodyADF(heading string, incident *models.Incident, rca *models.RCA, approver string) map[string]interface{} {
	var content []interface{}

	title := fmt.Sprintf("%s — %s", heading, incident.DisplayID)
	if incident.Title != "" {
		title = fmt.Sprintf("%s — %s: %s", heading, incident.DisplayID, incident.Title)
	}
	content = appendADFCommentParagraph(content, title)

	if approver != "" {
		content = appendADFCommentParagraph(content, fmt.Sprintf("RCA approved by: %s", approver))
	}

	content = append(content, map[string]interface{}{
		"type":    "paragraph",
		"content": []interface{}{map[string]interface{}{"type": "text", "text": "---"}},
	})

	if summary := rca.ContentSummary(); summary != "" {
		content = appendADFCommentParagraph(content, summary)
	}
	if description := rca.ContentDescription(); description != "" {
		content = appendADFCommentParagraph(content, description)
	}

	return map[string]interface{}{"type": "doc", "version": 1, "content": content}
}

func splitNoteLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

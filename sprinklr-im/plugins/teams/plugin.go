package teams

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/datatypes"
)

// Plugin is the Microsoft Teams bridge plugin implementation.
type Plugin struct {
	cfg         *Config
	graphClient *GraphClient
}

// NewPlugin creates a new Microsoft Teams bridge plugin.
func NewPlugin(cfg *Config) *Plugin {
	slog.Debug("Teams plugin initialization",
		"tenant_id", cfg.TenantID,
		"client_id", cfg.ClientID,
		"client_secret_configured", cfg.ClientSecret != "",
		"graph_scopes", cfg.GraphScopes,
		"graph_api_base_url", cfg.GraphAPIBaseURL,
		"token_endpoint_base_url", cfg.TokenEndpointBaseURL,
	)
	slog.Debug("Teams config loaded",
		"tenant_id", cfg.TenantID,
		"client_id", cfg.ClientID,
		"graph_scope", cfg.GraphScopes,
	)
	return &Plugin{
		cfg:         cfg,
		graphClient: NewGraphClient(cfg),
	}
}

// Name returns the plugin provider name.
func (p *Plugin) Name() string {
	return "teams"
}

// CreateBridge creates a Teams meeting bridge for an incident.
func (p *Plugin) CreateBridge(ctx context.Context, incident *models.Incident) (*models.Bridge, error) {
	slog.InfoContext(ctx, "Teams bridge creation started",
		"incident_id", incident.ID,
		"incident_display_id", incident.DisplayID,
		"incident_title", incident.Title,
		"incident_description", incident.Description,
		"incident_severity", incident.Severity,
		"incident_service", incident.Service,
		"incident_team", incident.Team,
		"incident_customer_id", incident.CustomerID,
		"incident_workflow_name", incident.WorkflowName,
		"incident_current_state", incident.CurrentState,
		"incident_metadata", incident.Metadata,
		"provider", p.Name(),
	)
	meetingURL, meetingID, chatID, err := p.graphClient.CreateMeeting(ctx, incident.Title)
	if err != nil {
		slog.ErrorContext(ctx, "Teams bridge creation failed",
			"incident_id", incident.ID,
			"incident_title", incident.Title,
			"provider", p.Name(),
			"error", err,
		)
		return nil, err
	}
	slog.InfoContext(ctx, "Teams meeting values returned",
		"incident_id", incident.ID,
		"meeting_url", meetingURL,
		"meeting_id", meetingID,
	)

	bridge := &models.Bridge{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Provider:   p.Name(),
		ExternalID: meetingID,
		URL:        meetingURL,
		Metadata: datatypes.JSONMap{
			"meeting_subject":   incident.Title,
			"chat_id":           chatID,
			"online_meeting_id": meetingID,
		},
		CreatedAt: time.Now(),
	}

	slog.InfoContext(ctx, "Teams bridge created in plugin",
		"incident_id", incident.ID,
		"bridge_incident_id", bridge.IncidentID,
		"bridge_provider", bridge.Provider,
		"bridge_external_id", bridge.ExternalID,
		"bridge_url", bridge.URL,
		"bridge_metadata", bridge.Metadata,
	)
	return bridge, nil
}

// AddParticipant adds a participant to the Teams meeting bridge.
func (p *Plugin) AddParticipant(
	ctx context.Context,
	bridge *models.Bridge,
	email string,
	name string,
) (datatypes.JSONMap, error) {
	slog.InfoContext(ctx, "Teams add participant started",
		"bridge_id", bridge.ID,
		"bridge_incident_id", bridge.IncidentID,
		"bridge_provider", bridge.Provider,
		"bridge_external_id", bridge.ExternalID,
		"bridge_url", bridge.URL,
		"bridge_metadata", bridge.Metadata,
		"email", email,
		"name", name,
	)

	meetingID, ok := bridge.Metadata["online_meeting_id"].(string)
	if !ok || meetingID == "" {
		slog.ErrorContext(ctx, "Teams add participant failed: missing meeting ID",
			"bridge_id", bridge.ID,
			"bridge_metadata", bridge.Metadata,
		)
		return nil, errors.New("missing Teams meeting ID")
	}

	if email == "" {
		slog.ErrorContext(ctx, "Teams add participant failed: email required",
			"bridge_id", bridge.ID,
			"name", name,
		)
		return nil, errors.New("participant email required")
	}

	// - Graph call
	if err := p.graphClient.AddParticipantToMeeting(ctx, meetingID, email); err != nil {
		slog.ErrorContext(ctx, "Teams add participant Graph call failed",
			"bridge_id", bridge.ID,
			"meeting_id", meetingID,
			"email", email,
			"name", name,
			"error", err,
		)
		return nil, err
	}

	// - Build new metadata (deep copy to avoid mutation)
	newMetadata := datatypes.JSONMap{}
	for k, v := range bridge.Metadata {
		newMetadata[k] = v
	}

	// Extract existing participant emails from any format
	participantEmails := []string{}
	if existing, found := newMetadata["participants"].([]interface{}); found {
		for _, item := range existing {
			switch v := item.(type) {
			case string:
				participantEmails = append(participantEmails, v)
			case map[string]interface{}:
				if e, ok := v["email"].(string); ok && e != "" {
					participantEmails = append(participantEmails, e)
				}
			case datatypes.JSONMap:
				if e, ok := v["email"].(string); ok && e != "" {
					participantEmails = append(participantEmails, e)
				}
			}
		}
	} else if existing, found := newMetadata["participants"].([]string); found {
		participantEmails = append(participantEmails, existing...)
	}

	// Check if already present
	for _, e := range participantEmails {
		if strings.EqualFold(e, email) {
			slog.InfoContext(ctx, "Teams add participant skipped: already present",
				"bridge_id", bridge.ID,
				"email", email,
			)
			return newMetadata, nil
		}
	}

	participantEmails = append(participantEmails, email)

	// Store as structured format for frontend compatibility
	structuredParticipants := []map[string]interface{}{}
	for _, e := range participantEmails {
		structuredParticipants = append(structuredParticipants, map[string]interface{}{
			"email":       e,
			"displayName": "",
			"source":      "legacy",
		})
	}

	newMetadata["participants"] = structuredParticipants

	slog.InfoContext(ctx, "Teams add participant completed",
		"bridge_id", bridge.ID,
		"meeting_id", meetingID,
		"email", email,
		"name", name,
		"participant_count", len(participantEmails),
		"new_metadata", newMetadata,
	)
	return newMetadata, nil
}

func (p *Plugin) SearchUsers(ctx context.Context, query string) ([]plugins.UserInfo, error) {
	slog.DebugContext(ctx, "Teams user search started",
		"query", query,
	)

	graphUsers, err := p.graphClient.SearchUsers(ctx, query)
	if err != nil {
		slog.ErrorContext(ctx, "Teams user search Graph call failed",
			"query", query,
			"error", err,
		)
		return nil, err
	}

	results := make([]plugins.UserInfo, 0, len(graphUsers))
	for _, u := range graphUsers {
		email := u.Mail
		if email == "" {
			email = u.UPN
		}

		results = append(results, plugins.UserInfo{
			ID:          u.ID,
			DisplayName: u.DisplayName,
			Email:       email,
		})
	}

	slog.DebugContext(ctx, "Teams user search completed",
		"query", query,
		"result_count", len(results),
	)

	return results, nil
}

func (p *Plugin) GetMeetingParticipants(ctx context.Context, bridge *models.Bridge) ([]plugins.MeetingParticipant, error) {
	slog.InfoContext(ctx, "Teams get meeting participants started",
		"bridge_id", bridge.ID,
		"bridge_incident_id", bridge.IncidentID,
		"bridge_provider", bridge.Provider,
		"bridge_external_id", bridge.ExternalID,
	)

	meetingID, ok := bridge.Metadata["online_meeting_id"].(string)
	if !ok || meetingID == "" {
		slog.ErrorContext(ctx, "Teams get meeting participants failed: missing meeting ID",
			"bridge_id", bridge.ID,
			"bridge_metadata", bridge.Metadata,
		)
		return nil, errors.New("missing Teams meeting ID")
	}

	participants, err := p.graphClient.GetMeetingParticipants(ctx, meetingID)
	if err != nil {
		slog.ErrorContext(ctx, "Teams get meeting participants Graph call failed",
			"bridge_id", bridge.ID,
			"meeting_id", meetingID,
			"error", err,
		)
		return nil, err
	}

	result := make([]plugins.MeetingParticipant, len(participants))
	for i, p := range participants {
		result[i] = plugins.MeetingParticipant{
			ID:          p.ID,
			DisplayName: p.DisplayName,
			Email:       p.Email,
			Status:      p.Status,
		}
	}

	slog.InfoContext(ctx, "Teams get meeting participants completed",
		"bridge_id", bridge.ID,
		"meeting_id", meetingID,
		"participant_count", len(result),
	)

	return result, nil

}
func (p *Plugin) FetchChatEvents(
	ctx context.Context,
	incident *models.Incident,
) ([]models.ContextEvent, error) {

	var bridge *models.Bridge
	for i := range incident.Bridges {
		if incident.Bridges[i].Provider == "teams" {
			bridge = &incident.Bridges[i]
			break
		}
	}
	if bridge == nil {
		return nil, nil
	}

	meetingID := bridge.ExternalID

	msgs, err := p.graphClient.GetMeetingChatMessages(ctx, meetingID)
	if err != nil {
		return nil, err
	}

	var events []models.ContextEvent

	for _, m := range msgs {

		body, _ := m["body"].(map[string]interface{})
		content, _ := body["content"].(string)

		ts, _ := m["createdDateTime"].(string)
		t, _ := time.Parse(time.RFC3339, ts)

		from := ""
		if f, ok := m["from"].(map[string]interface{}); ok {
			if u, ok := f["user"].(map[string]interface{}); ok {
				from, _ = u["displayName"].(string)
			}
		}

		events = append(events, models.ContextEvent{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Source:     "teams",
			SourceID:   fmt.Sprintf("%v", m["id"]),
			EventType:  "chat",
			Text:       content,
			Author:     from,
			OccurredAt: t,
			IngestedAt: time.Now(),
		})
	}

	return events, nil
}

func (p *Plugin) FetchTranscriptEvents(
	ctx context.Context,
	incident *models.Incident,
) ([]models.ContextEvent, error) {

	var bridge *models.Bridge
	for i := range incident.Bridges {
		if incident.Bridges[i].Provider == "teams" {
			bridge = &incident.Bridges[i]
			break
		}
	}
	if bridge == nil {
		return nil, nil
	}

	meetingID := bridge.ExternalID

	transcripts, err := p.graphClient.GetTranscripts(ctx, meetingID)
	if err != nil {
		return nil, err
	}

	var events []models.ContextEvent

	for _, tdata := range transcripts {

		id := fmt.Sprintf("%v", tdata["id"])

		content, err := p.graphClient.GetTranscriptContent(ctx, meetingID, id)
		if err != nil {
			continue
		}

		if content == "" {
			continue
		}

		ts, _ := tdata["createdDateTime"].(string)

		t := time.Now()
		if ts != "" {
			if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
				t = parsed
			}
		}

		events = append(events, models.ContextEvent{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Source:     "teams",
			SourceID:   fmt.Sprintf("transcript-%v", tdata["id"]),
			EventType:  "transcript",
			Text:       parseVTT(content),
			Author:     "meeting",
			OccurredAt: t,
			IngestedAt: time.Now(),
		})
	}

	return events, nil
}

func parseVTT(text string) string {

	lines := strings.Split(text, "\n")

	var cleaned []string

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if strings.Contains(line, "-->") {
			continue
		}

		if strings.HasPrefix(line, "WEBVTT") {
			continue
		}

		if strings.Contains(line, "<v") {

			line = strings.ReplaceAll(line, "<v ", "")
			line = strings.ReplaceAll(line, "</v>", "")
			line = strings.Replace(line, ">", ": ", 1)

			cleaned = append(cleaned, line)
		}
	}

	return strings.Join(cleaned, "\n")
}

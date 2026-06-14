package service

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/gorm"
)

type SummaryService struct {
	db       *gorm.DB
	registry plugins.PluginRegistry
}

func NewSummaryService(db *gorm.DB, registry plugins.PluginRegistry) *SummaryService {
	return &SummaryService{
		db:       db,
		registry: registry,
	}
}

func (s *SummaryService) Generate(ctx context.Context, incidentID uuid.UUID) error {

	//1. Get summary plugin
	plugin, err := s.registry.GetSummaryPlugin()
	if err != nil {
		return err
	}

	//2. Load the latest summary so we can generate only from genuinely new events.
	var latest models.Summary
	var incident models.Incident
	previous := (*plugins.SummaryOutput)(nil)
	if err := s.db.Where("incident_id = ?", incidentID).Order("version DESC").First(&latest).Error; err == nil {
		previous = summaryOutputFromJSON(latest.SummaryJSON)
	} else if err != gorm.ErrRecordNotFound {
		log.Println("failed to read previous summary for incremental context:", err)
	}

	if err := s.db.Preload("Tickets").Preload("Bridges").Where("id = ?", incidentID).First(&incident).Error; err != nil {
		return err
	}

	//3. Fetch all context events for this incident and keep only the ones ingested after the last summary.
	var events []models.ContextEvent
	if err := s.db.
		Where("incident_id = ?", incidentID).
		Order("occurred_at ASC").
		Find(&events).Error; err != nil {
		return err
	}

	events = filterNewEvents(events, latest)

	//SAFETY: no new events → skip generation and storage
	if len(events) == 0 {
		return nil
	}

	input := &plugins.SummaryInput{
		IncidentID: incidentID.String(),
		Events:     mapEvents(events),
		Previous:   previous,
	}

	//4. Generate summary
	output, err := plugin.Generate(ctx, input)
	if err != nil {
		return err
	}
	if len(output.MissingSources) == 0 {
		output.MissingSources = inferMissingSources(incident, events)
	}

	//5. VERSIONING FIX (IMPORTANT)
	version := 1

	err = s.db.
		Where("incident_id = ?", incidentID).
		Order("version DESC").
		First(&latest).Error

	if err == nil {
		version = latest.Version + 1
	} else if err != gorm.ErrRecordNotFound {
		log.Println("failed reading latest summary, fallback to v1:", err)
		version = 1
	}

	//6. SAVE summary (WITH TIMESTAMP)
	summary := &models.Summary{
		ID:          uuid.New(),
		IncidentID:  incidentID,
		Version:     version,
		Status:      "success",
		GeneratedAt: time.Now(),
		SummaryJSON: map[string]interface{}{
			"what_happened":   output.WhatHappened,
			"current_state":   output.CurrentState,
			"current_impact":  output.CurrentImpact,
			"actions_taken":   output.ActionsTaken,
			"open_questions":  output.OpenQuestions,
			"next_steps":      output.NextSteps,
			"confidence":      output.Confidence,
			"missing_sources": output.MissingSources,
		},
	}

	if err := s.db.Create(summary).Error; err != nil {
		log.Println("failed to save summary:", err)
		return err
	}

	lastEvent := events[len(events)-1]

	cursor := models.SummaryCursor{IncidentID: incidentID}
	if err := s.db.FirstOrCreate(&cursor, models.SummaryCursor{IncidentID: incidentID}).Error; err != nil {
		log.Println("failed to ensure summary cursor:", err)
		return err
	}

	cursor.LastEventID = lastEvent.ID
	cursor.LastOccurredAt = lastEvent.OccurredAt
	cursor.LastSummaryVersion = version
	cursor.UpdatedAt = time.Now()

	if err := s.db.Save(&cursor).Error; err != nil {
		log.Println("failed to save summary cursor:", err)
		return err
	}

	return nil
}

// helper: map DB events → plugin events
func filterNewEvents(events []models.ContextEvent, latest models.Summary) []models.ContextEvent {
	if latest.ID == uuid.Nil || latest.GeneratedAt.IsZero() {
		return events
	}

	filtered := make([]models.ContextEvent, 0, len(events))
	for _, event := range events {
		if !event.IngestedAt.IsZero() && event.IngestedAt.After(latest.GeneratedAt) {
			filtered = append(filtered, event)
			continue
		}
		if !event.OccurredAt.IsZero() && event.OccurredAt.After(latest.GeneratedAt) {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func inferMissingSources(incident models.Incident, events []models.ContextEvent) []string {
	missing := make([]string, 0, 2)

	hasJira := false
	for _, ticket := range incident.Tickets {
		if ticket.PluginName == "jira" {
			hasJira = true
			break
		}
	}
	if hasJira && !hasEvent(events, "jira", "comment") {
		missing = append(missing, "jira_comments")
	}

	hasTeams := false
	for _, bridge := range incident.Bridges {
		if bridge.Provider == "teams" {
			hasTeams = true
			break
		}
	}
	if hasTeams && !hasEvent(events, "teams", "transcript") {
		missing = append(missing, "teams_transcript")
	}

	return missing
}

func hasEvent(events []models.ContextEvent, source, eventType string) bool {
	for _, event := range events {
		if event.Source == source && event.EventType == eventType {
			return true
		}
	}
	return false
}

func summaryOutputFromJSON(data map[string]interface{}) *plugins.SummaryOutput {
	out := &plugins.SummaryOutput{}
	if status, ok := data["status"].(string); ok {
		out.Status = status
	}
	if currentState, ok := data["current_state"].(string); ok {
		out.CurrentState = currentState
	}
	if whatHappened, ok := data["what_happened"].(string); ok {
		out.WhatHappened = whatHappened
	}
	if currentImpact, ok := data["current_impact"].(string); ok {
		out.CurrentImpact = currentImpact
	}
	if actionsTaken, ok := data["actions_taken"].(string); ok {
		out.ActionsTaken = actionsTaken
	}
	if confidence, ok := data["confidence"].(string); ok {
		out.Confidence = confidence
	}
	if openQuestions, ok := data["open_questions"].([]interface{}); ok {
		out.OpenQuestions = toStringSlice(openQuestions)
	}
	if nextSteps, ok := data["next_steps"].([]interface{}); ok {
		out.NextSteps = toStringSlice(nextSteps)
	}
	if missingSources, ok := data["missing_sources"].([]interface{}); ok {
		out.MissingSources = toStringSlice(missingSources)
	}
	return out
}

func toStringSlice(values []interface{}) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func mapEvents(events []models.ContextEvent) []plugins.ContextEvent {
	result := make([]plugins.ContextEvent, 0, len(events))

	for _, e := range events {
		result = append(result, plugins.ContextEvent{
			Text:       e.Text,
			Source:     e.Source,
			EventType:  e.EventType,
			OccurredAt: e.OccurredAt,
		})
	}

	return result
}

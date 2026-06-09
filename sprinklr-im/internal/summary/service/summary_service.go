package service

import (
	"context"
	"log"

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

	// ✅ 1. Get summary plugin
	plugin, err := s.registry.GetSummaryPlugin()
	if err != nil {
		return err
	}

	// ✅ 2. Fetch all context events
	var events []models.ContextEvent
	if err := s.db.
		Where("incident_id = ?", incidentID).
		Order("occurred_at ASC").
		Find(&events).Error; err != nil {
		return err
	}

	// ✅ 3. Map events to plugin input
	input := &plugins.SummaryInput{
		IncidentID: incidentID.String(),
		Events:     mapEvents(events),
	}

	// ✅ ✅ ✅ CORE CALL (IMPORTANT)
	output, err := plugin.Generate(ctx, input)
	if err != nil {
		return err
	}

	// ✅ 4. Save summary
	summary := &models.Summary{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Version:    1, // will improve later (incremental versioning)
		Status:     "success",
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

	return nil
}

// ✅ helper: map DB events to plugin events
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

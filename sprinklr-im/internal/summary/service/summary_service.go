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

	//2. Fetch all context events (FULL CONTEXT)
	var events []models.ContextEvent
	if err := s.db.
		Where("incident_id = ?", incidentID).
		Order("occurred_at ASC").
		Find(&events).Error; err != nil {
		return err
	}

	//SAFETY: no events → skip generation
	if len(events) == 0 {
		return nil
	}

	//3. Map events to plugin input
	input := &plugins.SummaryInput{
		IncidentID: incidentID.String(),
		Events:     mapEvents(events),
	}

	//4. Generate summary
	output, err := plugin.Generate(ctx, input)
	if err != nil {
		return err
	}

	//5. VERSIONING FIX (IMPORTANT)
	var latest models.Summary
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

	return nil
}

// helper: map DB events → plugin events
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

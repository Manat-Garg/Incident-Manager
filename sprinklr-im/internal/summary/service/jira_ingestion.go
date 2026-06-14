package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/integrations/jira"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/gorm"
)

type JiraIngestionService struct {
	db       *gorm.DB
	registry plugins.PluginRegistry
}

func NewJiraIngestionService(db *gorm.DB, registry plugins.PluginRegistry) *JiraIngestionService {
	return &JiraIngestionService{
		db:       db,
		registry: registry,
	}
}

func (s *JiraIngestionService) Ingest(ctx context.Context, incidentID uuid.UUID) error {

	var incident models.Incident
	if err := s.db.Preload("Tickets").
		First(&incident, "id = ?", incidentID).Error; err != nil {
		return err
	}

	plugin, err := s.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	// ✅ ensure jira only
	if plugin.Name() != "jira" {
		return nil
	}

	jiraPlugin, ok := plugin.(*jira.JiraPlugin)
	if !ok {
		return nil
	}

	events, err := jiraPlugin.FetchComments(ctx, &incident)
	if err != nil {
		return err
	}

	for _, e := range events {

		// ✅ dedup
		var count int64
		s.db.Model(&models.ContextEvent{}).
			Where("source = ? AND source_id = ?", "jira", e.SourceID).
			Count(&count)

		if count > 0 {
			continue
		}

		_ = s.db.Create(&e)
	}

	return nil
}

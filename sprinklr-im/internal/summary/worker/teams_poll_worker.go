package worker

import (
	"context"
	"log"
	"time"

	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/gorm"
)

type TeamsPollWorker struct {
	db            *gorm.DB
	registry      plugins.PluginRegistry
	summaryWorker *SummaryWorker
}

func NewTeamsPollWorker(
	db *gorm.DB,
	registry plugins.PluginRegistry,
	summaryWorker *SummaryWorker,
) *TeamsPollWorker {
	return &TeamsPollWorker{
		db:            db,
		registry:      registry,
		summaryWorker: summaryWorker,
	}
}

func (w *TeamsPollWorker) Name() string {
	return "teams-poll-worker"
}

func (w *TeamsPollWorker) Start(ctx context.Context) {

	//your time requirement
	ticker := time.NewTicker(20 * time.Minute)
	defer ticker.Stop()

	log.Println("teams poll worker started")

	for {
		select {

		case <-ctx.Done():
			log.Println("teams poll worker shutting down")
			return

		case <-ticker.C:
			w.poll(ctx)
		}
	}
}

func (w *TeamsPollWorker) poll(ctx context.Context) {

	var incidents []models.Incident

	//IMPORTANT: preload bridges
	if err := w.db.Preload("Bridges").Find(&incidents).Error; err != nil {
		log.Println("teams poll: failed fetching incidents:", err)
		return
	}

	plugin, err := w.registry.GetBridgePlugin("teams")
	if err != nil {
		log.Println("teams poll: plugin not found:", err)
		return
	}

	type teamsFetcher interface {
		FetchChatEvents(context.Context, *models.Incident) ([]models.ContextEvent, error)
		FetchTranscriptEvents(context.Context, *models.Incident) ([]models.ContextEvent, error)
	}

	fetcher, ok := plugin.(teamsFetcher)
	if !ok {
		log.Println("teams plugin missing fetch methods")
		return
	}

	for _, inc := range incidents {

		//FETCH BOTH SOURCES
		chatEvents, err1 := fetcher.FetchChatEvents(ctx, &inc)
		transcriptEvents, err2 := fetcher.FetchTranscriptEvents(ctx, &inc)

		if err1 != nil {
			log.Println("teams chat fetch error:", err1)
		}
		if err2 != nil {
			log.Println("teams transcript fetch error:", err2)
		}

		events := append(chatEvents, transcriptEvents...)

		newEvents := 0

		for _, e := range events {

			//DEDUP SAME AS JIRA
			var count int64
			w.db.Model(&models.ContextEvent{}).
				Where("source = ? AND source_id = ?", "teams", e.SourceID).
				Count(&count)

			if count > 0 {
				continue
			}

			w.db.Create(&e)
			newEvents++
		}

		//TRIGGER SUMMARY
		if newEvents > 0 {
			log.Println("teams events → triggering summary:", inc.ID)
			w.summaryWorker.Trigger(inc.ID)
		}

		log.Printf("teams poll: incident=%s newEvents=%d", inc.ID, newEvents)
	}
}

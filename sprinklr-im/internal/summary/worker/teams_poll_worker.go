package worker

import (
	"context"
	"log"
	"os"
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

	interval := 20 * time.Minute
	if os.Getenv("ENV") == "local" {
		interval = 1 * time.Minute
	}

	ticker := time.NewTicker(interval)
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

	err := w.db.
		Preload("Bridges").
		Where("current_state NOT IN ?", []string{"resolved", "closed"}).
		Order("updated_at DESC").
		Limit(10).
		Find(&incidents).Error

	if err != nil {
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

		newEvents := 0

		// ✅ FETCH ONCE PER INCIDENT (FIXED)
		chatEvents, err1 := fetcher.FetchChatEvents(ctx, &inc)
		transcriptEvents, err2 := fetcher.FetchTranscriptEvents(ctx, &inc)

		if err1 != nil {
			log.Println("teams chat fetch error:", err1)
		}
		if err2 != nil {
			log.Println("teams transcript fetch error:", err2)
		}

		events := append(chatEvents, transcriptEvents...)

		// ✅ tag events with ONE teams bridge (safe fallback)
		var teamsBridgeID string
		for _, b := range inc.Bridges {
			if b.Provider == "teams" {
				teamsBridgeID = b.ID.String()
				break
			}
		}

		for i := range events {
			if events[i].Metadata == nil {
				events[i].Metadata = map[string]interface{}{}
			}
			events[i].Metadata["bridge_id"] = teamsBridgeID
		}

		// collect source IDs
		ids := make([]string, 0, len(events))
		for _, e := range events {
			ids = append(ids, e.SourceID)
		}

		if len(ids) == 0 {
			continue
		}

		// ✅ dedup
		var existing []string
		w.db.Model(&models.ContextEvent{}).
			Where("source = ? AND source_id IN ?", "teams", ids).
			Pluck("source_id", &existing)

		existingMap := make(map[string]bool)
		for _, id := range existing {
			existingMap[id] = true
		}

		for _, e := range events {

			if existingMap[e.SourceID] {
				continue
			}

			if err := w.db.Create(&e).Error; err != nil {
				log.Println("teams poll: insert failed:", err)
				continue
			}

			newEvents++
		}

		if newEvents > 0 {
			log.Println("teams events → triggering summary:", inc.ID)
			w.summaryWorker.Trigger(inc.ID)
		}

		log.Printf("teams poll: incident=%s newEvents=%d", inc.ID, newEvents)
	}
}

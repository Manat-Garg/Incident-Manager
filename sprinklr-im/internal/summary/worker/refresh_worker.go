package worker

import (
	"context"
	"log"
	"time"

	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type RefreshWorker struct {
	db            *gorm.DB
	summaryWorker *SummaryWorker
	pollInterval  time.Duration
}

func NewRefreshWorker(db *gorm.DB, summaryWorker *SummaryWorker) *RefreshWorker {
	return &RefreshWorker{
		db:            db,
		summaryWorker: summaryWorker,
		pollInterval:  time.Minute,
	}
}

func (w *RefreshWorker) Name() string {
	return "summary-refresh-worker"
}

func (w *RefreshWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	log.Println("summary refresh worker started")

	for {
		select {
		case <-ctx.Done():
			log.Println("summary refresh worker shutting down")
			return
		case <-ticker.C:
			w.poll(ctx)
		}
	}
}

func (w *RefreshWorker) poll(ctx context.Context) {
	var incidents []models.Incident

	err := w.db.
		Where("current_state NOT IN ?", []string{"resolved", "closed"}).
		Order("updated_at DESC").
		Limit(15).
		Find(&incidents).Error

	if err != nil {
		log.Println("summary refresh: failed fetching incidents:", err)
		return
	}

	for _, incident := range incidents {
		var count int64
		if err := w.db.Model(&models.ContextEvent{}).
			Where("incident_id = ?", incident.ID).
			Count(&count).Error; err != nil {

			log.Println("summary refresh: failed counting context events:", err)
			continue
		}

		if count == 0 {
			continue
		}

		log.Printf("summary refresh: triggering summary for incident=%s", incident.ID)
		w.summaryWorker.Trigger(incident.ID)
	}
}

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
  ticker := time.NewTicker(1 * time.Minute)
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
    Limit(1).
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

    chatEvents, err1 := fetcher.FetchChatEvents(ctx, &inc)
    transcriptEvents, err2 := fetcher.FetchTranscriptEvents(ctx, &inc)

    if err1 != nil {
      log.Println("teams chat fetch error:", err1)
    }
    if err2 != nil {
      log.Println("teams transcript fetch error:", err2)
    }

    events := append(chatEvents, transcriptEvents...)

    // collect IDs
    ids := make([]string, 0, len(events))
    for _, e := range events {
      ids = append(ids, e.SourceID)
    }
    if len(ids) == 0 {
      continue
    }
    // fetch existing
    var existing []string
    w.db.Model(&models.ContextEvent{}).
      Where("source = ? AND source_id IN ?", "teams", ids).
      Pluck("source_id", &existing)

    // build lookup map
    existingMap := make(map[string]bool)
    for _, id := range existing {
      existingMap[id] = true
    }

    newEvents := 0

    for _, e := range events {

      if existingMap[e.SourceID] {
        continue
      }

      // Stamp ingestion time so the summary service treats freshly polled
      // events as new (filterNewEvents compares IngestedAt against the last
      // summary; a zero value would fall back to OccurredAt, which for past
      // chat/transcript events predates the summary and would be skipped).
      e.IngestedAt = time.Now()

      if err := w.db.Create(&e).Error; err != nil {
        log.Println("teams poll: failed to insert event:", err)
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

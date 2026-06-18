package worker

import (
  "context"
  "log"
  "time"

  "github.com/sprinklr/im-core/models"
  "github.com/sprinklr/im-core/plugins"
  "gorm.io/gorm"
)

type JiraPollWorker struct {
  db            *gorm.DB
  registry      plugins.PluginRegistry
  summaryWorker *SummaryWorker
  pollInterval  time.Duration
}

func NewJiraPollWorker(
  db *gorm.DB,
  registry plugins.PluginRegistry,
  summaryWorker *SummaryWorker,
) *JiraPollWorker {
  return &JiraPollWorker{
    db:            db,
    registry:      registry,
    summaryWorker: summaryWorker,
    pollInterval:  1 * time.Minute,
  }
}

func (w *JiraPollWorker) Name() string {
  return "jira-poll-worker"
}

func (w *JiraPollWorker) Start(ctx context.Context) {

  ticker := time.NewTicker(w.pollInterval)
  defer ticker.Stop()

  log.Println("jira poll worker started")

  for {
    select {

    case <-ctx.Done():
      log.Println("jira poll worker shutting down")
      return

    case <-ticker.C:
      w.poll(ctx)
    }
  }
}

func (w *JiraPollWorker) poll(ctx context.Context) {

  var incidents []models.Incident

  if err := w.db.Preload("Tickets").Where("current_state NOT IN ?", []string{"resolved", "closed"}).
    Order("updated_at DESC").
    Limit(10).
    Find(&incidents).Error; err != nil {
    log.Println("jira poll: failed fetching incidents:", err)
    return
  }

  plugin, err := w.registry.GetTicketingPlugin()
  if err != nil {
    log.Println("jira poll: plugin error:", err)
    return
  }

  if plugin.Name() != "jira" {
    return
  }

  jiraPlugin, ok := plugin.(interface {
    FetchComments(context.Context, *models.Incident) ([]models.ContextEvent, error)
  })
  if !ok {
    log.Println("jira poll: FetchComments not supported")
    return
  }

  for _, incident := range incidents {

    hasJira := false
    for _, t := range incident.Tickets {
      if t.PluginName == "jira" {
        hasJira = true
        break
      }
    }

    if !hasJira {
      continue
    }

    events, err := jiraPlugin.FetchComments(ctx, &incident)
    if err != nil {
      log.Println("jira poll fetch error:", err)
      continue
    }

    newEvents := 0

    for _, e := range events {

      // ✅ DEDUP (source + source_id)
      var count int64
      err := w.db.Model(&models.ContextEvent{}).
        Where("source = ? AND source_id = ?", "jira", e.SourceID).
        Count(&count).Error

      if err != nil {
        log.Println("dedup check failed:", err)
        continue
      }

      if count > 0 {
        continue
      }

      // Stamp ingestion time so the summary service treats freshly polled
      // events as new (filterNewEvents compares IngestedAt against the last
      // summary; a zero value would fall back to OccurredAt, which for past
      // Jira comments predates the summary and would be skipped).
      e.IngestedAt = time.Now()

      if err := w.db.Create(&e).Error; err != nil {
        log.Println("failed to insert jira event:", err)
        continue
      }

      newEvents++
    }

    // ✅ DEBUG LOG
    log.Printf("jira poll: incident=%s newEvents=%d", incident.ID, newEvents)

    if newEvents > 0 {
      log.Println("jira events ingested → triggering summary:", incident.ID)
      w.summaryWorker.Trigger(incident.ID)
    }
  }
}

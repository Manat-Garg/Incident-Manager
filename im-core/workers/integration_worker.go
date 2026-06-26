package workers

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/models"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	MaxAttempts   = 5
	BatchSize     = 10
	WorkerTimeout = 2 * time.Minute

	// Recover jobs stuck in RUNNING state
	RunningJobTimeout = 15 * time.Minute
)

type IntegrationWorker struct {
	db       *gorm.DB
	registry *engine.PluginRegistry
}

func NewIntegrationWorker(
	db *gorm.DB,
	registry *engine.PluginRegistry,
) *IntegrationWorker {
	return &IntegrationWorker{
		db:       db,
		registry: registry,
	}
}

func (w *IntegrationWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("integration worker started")

	for {
		select {

		case <-ctx.Done():
			log.Println("integration worker shutting down")
			return

		case <-ticker.C:
			w.recoverStaleJobs()
			w.processJobs(ctx)
		}
	}
}

func (w *IntegrationWorker) processJobs(ctx context.Context) {

	jobs, err := w.claimPendingJobs()

	if err != nil {
		log.Printf("failed claiming jobs: %v", err)
		return
	}

	for _, job := range jobs {
		w.handleJob(ctx, &job)
	}
}

func (w *IntegrationWorker) claimPendingJobs() ([]models.IntegrationJob, error) {

	var jobs []models.IntegrationJob

	tx := w.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// ------------------------------------------------------------
	// Atomically claim jobs
	// ------------------------------------------------------------

	err := tx.Raw(`
		UPDATE integration_jobs
		SET
			status = ?,
			updated_at = ?
		WHERE id IN (
			SELECT id
			FROM integration_jobs
			WHERE status = ?
			AND (
				next_retry IS NULL
				OR next_retry <= ?
			)
			ORDER BY created_at ASC
			LIMIT ?
			FOR UPDATE SKIP LOCKED
		)
		RETURNING *
	`,
		models.JobRunning,
		time.Now(),
		models.JobPending,
		time.Now(),
		BatchSize,
	).Scan(&jobs).Error

	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return jobs, nil
}

func (w *IntegrationWorker) recoverStaleJobs() {

	staleTime := time.Now().Add(-RunningJobTimeout)

	err := w.db.
		Model(&models.IntegrationJob{}).
		Where(`
			status = ?
			AND updated_at < ?
		`,
			models.JobRunning,
			staleTime,
		).
		Updates(map[string]interface{}{
			"status":     models.JobPending,
			"last_error": "job recovered after worker crash",
		}).Error

	if err != nil {
		log.Printf("failed recovering stale jobs: %v", err)
	}
}

func (w *IntegrationWorker) handleJob(
	ctx context.Context,
	job *models.IntegrationJob,
) {

	// ------------------------------------------------------------
	// Panic Recovery
	// ------------------------------------------------------------

	defer func() {

		if r := recover(); r != nil {

			log.Printf(
				"panic while processing job: job_id=%s panic=%v",
				job.ID,
				r,
			)

			saveErr := w.db.
				Model(job).
				Updates(map[string]interface{}{
					"status":     models.JobFailed,
					"last_error": fmt.Sprintf("panic: %v", r),
				}).Error

			if saveErr != nil {
				log.Printf(
					"failed saving panic state: job_id=%s err=%v",
					job.ID,
					saveErr,
				)
			}
		}
	}()

	// ------------------------------------------------------------
	// Job Timeout
	// ------------------------------------------------------------

	jobCtx, cancel := context.WithTimeout(
		ctx,
		WorkerTimeout,
	)

	defer cancel()

	var err error

	// ------------------------------------------------------------
	// Execute Job
	// ------------------------------------------------------------

	switch job.Type {

	case "ticket.create":
		err = w.handleTicketCreate(jobCtx, job)

	case "bridge.create":
		err = w.handleBridgeCreate(jobCtx, job)

	case "actionitem.create":
		err = w.handleActionItemCreate(jobCtx, job)

	case "actionitem.update":
		err = w.handleActionItemUpdate(jobCtx, job)

	case "note.create":
		err = w.handleNoteCreate(jobCtx, job)

	case "rca.approved":
		err = w.handleRCAApproved(jobCtx, job)

	default:
		err = fmt.Errorf(
			"unknown job type: %s",
			job.Type,
		)
	}

	// ------------------------------------------------------------
	// Failure Handling
	// ------------------------------------------------------------

	if err != nil {

		job.Attempts += 1
		job.LastError = err.Error()

		// --------------------------------------------------------
		// Exhausted Retries
		// --------------------------------------------------------

		if job.Attempts >= MaxAttempts {

			saveErr := w.db.
				Model(job).
				Updates(map[string]interface{}{
					"status":     models.JobFailed,
					"attempts":   job.Attempts,
					"last_error": job.LastError,
					"next_retry": nil,
					"updated_at": time.Now(),
				}).Error

			if saveErr != nil {
				log.Printf(
					"failed saving failed job state: job_id=%s err=%v",
					job.ID,
					saveErr,
				)
			}

			log.Printf(
				"job permanently failed: job_id=%s attempts=%d err=%v",
				job.ID,
				job.Attempts,
				err,
			)

			return
		}

		// --------------------------------------------------------
		// Exponential Backoff + Jitter
		// --------------------------------------------------------

		backoff := time.Duration(
			math.Pow(2, float64(job.Attempts)),
		) * time.Minute

		jitter := time.Duration(
			rand.Intn(30),
		) * time.Second

		backoff += jitter

		nextRetry := time.Now().Add(backoff)

		saveErr := w.db.
			Model(job).
			Updates(map[string]interface{}{
				"status":     models.JobPending,
				"attempts":   job.Attempts,
				"last_error": job.LastError,
				"next_retry": nextRetry,
				"updated_at": time.Now(),
			}).Error

		if saveErr != nil {
			log.Printf(
				"failed scheduling retry: job_id=%s err=%v",
				job.ID,
				saveErr,
			)
		}

		log.Printf(
			"job scheduled for retry: job_id=%s attempts=%d retry_at=%v err=%v",
			job.ID,
			job.Attempts,
			nextRetry,
			err,
		)

		return
	}

	// ------------------------------------------------------------
	// Success
	// ------------------------------------------------------------

	saveErr := w.db.
		Model(job).
		Updates(map[string]interface{}{
			"status":     models.JobCompleted,
			"last_error": "",
			"next_retry": nil,
			"updated_at": time.Now(),
		}).Error

	if saveErr != nil {

		log.Printf(
			"failed saving completed job state: job_id=%s err=%v",
			job.ID,
			saveErr,
		)

		return
	}

	log.Printf(
		"job completed successfully: job_id=%s type=%s",
		job.ID,
		job.Type,
	)
}

func (w *IntegrationWorker) handleTicketCreate(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	var incident models.Incident

	if err := w.db.
		First(&incident, "id = ?", job.IncidentID).
		Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	return plugin.OnCreated(ctx, &incident)
}

func (w *IntegrationWorker) handleBridgeCreate(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	var incident models.Incident

	if err := w.db.
		First(&incident, "id = ?", job.IncidentID).
		Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetBridgePlugin(job.Provider)
	if err != nil {
		return err
	}

	bridge, err := plugin.CreateBridge(ctx, &incident)
	if err != nil {
		return err
	}

	return w.db.Create(bridge).Error

}

func (w *IntegrationWorker) handleActionItemCreate(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	if job.Metadata == nil {
		return fmt.Errorf("missing metadata in actionitem.create job")
	}

	actionItemIDStr, ok := job.Metadata["action_item_id"].(string)
	if !ok {
		return fmt.Errorf("invalid action_item_id in job metadata")
	}

	actionItemID, err := uuid.Parse(actionItemIDStr)
	if err != nil {
		return fmt.Errorf("invalid action_item_id format: %s", actionItemIDStr)
	}

	var actionItem models.ActionItem
	if err := w.db.First(&actionItem, "id = ?", actionItemID).Error; err != nil {
		return err
	}

	var incident models.Incident
	if err := w.db.Preload("Tickets").
		First(&incident, "id = ?", actionItem.IncidentID).Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	return plugin.OnActionItemCreated(ctx, &incident, &actionItem)
}

func (w *IntegrationWorker) handleActionItemUpdate(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	if job.Metadata == nil {
		return fmt.Errorf("missing metadata in actionitem.update job")
	}

	actionItemIDStr, ok := job.Metadata["action_item_id"].(string)
	if !ok {
		return fmt.Errorf("invalid action_item_id in job metadata")
	}

	actionItemID, err := uuid.Parse(actionItemIDStr)
	if err != nil {
		return fmt.Errorf("invalid action_item_id format: %s", actionItemIDStr)
	}

	var actionItem models.ActionItem
	if err := w.db.First(&actionItem, "id = ?", actionItemID).Error; err != nil {
		return err
	}

	var incident models.Incident
	if err := w.db.Preload("Tickets").
		First(&incident, "id = ?", actionItem.IncidentID).Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	return plugin.OnActionItemUpdated(ctx, &incident, &actionItem)
}

func (w *IntegrationWorker) handleNoteCreate(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	if job.Metadata == nil {
		return fmt.Errorf("missing metadata in note.create job")
	}

	noteIDStr, ok := job.Metadata["note_id"].(string)
	if !ok {
		return fmt.Errorf("invalid note_id in job metadata")
	}

	noteID, err := uuid.Parse(noteIDStr)
	if err != nil {
		return fmt.Errorf("invalid note_id format: %s", noteIDStr)
	}

	var note models.Note
	if err := w.db.First(&note, "id = ?", noteID).Error; err != nil {
		return err
	}

	var incident models.Incident
	if err := w.db.Preload("Tickets").
		First(&incident, "id = ?", note.IncidentID).Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	return plugin.OnNoteCreated(ctx, &incident, &note)
}

func (w *IntegrationWorker) handleRCAApproved(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	if job.Metadata == nil {
		return fmt.Errorf("missing metadata in rca.approved job")
	}

	rcaIDStr, ok := job.Metadata["rca_id"].(string)
	if !ok {
		return fmt.Errorf("invalid rca_id in job metadata")
	}

	rcaID, err := uuid.Parse(rcaIDStr)
	if err != nil {
		return fmt.Errorf("invalid rca_id format: %s", rcaIDStr)
	}

	var rca models.RCA
	if err := w.db.First(&rca, "id = ?", rcaID).Error; err != nil {
		return err
	}

	if w.finalCommentPosted(rca.IncidentID) {
		return nil
	}

	var incident models.Incident
	if err := w.db.Preload("Tickets").
		First(&incident, "id = ?", rca.IncidentID).Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	if err := plugin.OnRCAApproved(ctx, &incident, &rca); err != nil {
		return err
	}

	return w.updateFinalCommentMetadata(&incident)
}

func (w *IntegrationWorker) finalCommentPosted(incidentID uuid.UUID) bool {
	var sent bool
	if err := w.db.Raw(
		`SELECT COALESCE(metadata->'rca_final_comment'->>'status', '') = 'sent' FROM incidents WHERE id = ?`,
		incidentID,
	).Scan(&sent).Error; err != nil {
		return false
	}
	return sent
}

func (w *IntegrationWorker) updateFinalCommentMetadata(incident *models.Incident) error {
	metadata := incident.Metadata
	if metadata == nil {
		metadata = datatypes.JSONMap{}
	}
	rcaFinal, _ := metadata["rca_final_comment"].(map[string]any)
	if rcaFinal == nil {
		if mapVal, ok := metadata["rca_final_comment"].(map[string]interface{}); ok {
			rcaFinal = mapVal
		} else {
			rcaFinal = make(map[string]any)
		}
	}
	rcaFinal["status"] = "sent"
	rcaFinal["posted_at"] = time.Now().UTC().Format(time.RFC3339)
	metadata["rca_final_comment"] = rcaFinal

	return w.db.Model(incident).Updates(map[string]any{
		"metadata": metadata,
	}).Error
}

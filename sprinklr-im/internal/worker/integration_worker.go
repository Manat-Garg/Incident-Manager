package worker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"math"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	MaxAttempts   = 5
	BatchSize     = 10
	WorkerTimeout = 2 * time.Minute

	// Recover jobs stuck in RUNNING state
	RunningJobTimeout = 15 * time.Minute

	// notification.trigger waits for an in-flight bridge.create so the meeting
	// URL is included in the alert. Bounded so a slow/failed bridge never blocks
	// the notification indefinitely.
	MaxBridgeWaitAttempts = 3
	BridgeWaitInterval    = 5 * time.Second
)

// errDeferRetry signals that a job was intentionally rescheduled by its handler
// (not a failure). handleJob treats it as a no-op: no attempt increment, no
// backoff, no completion.
var errDeferRetry = fmt.Errorf("job deferred")

// errPermanent marks a failure that will never succeed on retry (e.g. malformed
// job metadata, unknown job type). handleJob dead-letters these immediately
// instead of burning the full MaxAttempts with exponential backoff.
var errPermanent = errors.New("permanent job failure")

// permanentf wraps a formatted message as a permanent (non-retryable) error.
func permanentf(format string, args ...any) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), errPermanent)
}

type IntegrationWorker struct {
	db       *gorm.DB
	registry plugins.PluginRegistry
}

type onCallResolver interface {
	ResolveOnCall(ctx context.Context, incident *models.Incident) (*plugins.NotificationResult, error)
}

func NewIntegrationWorker(
	db *gorm.DB,
	registry plugins.PluginRegistry,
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

func (w *IntegrationWorker) Name() string {
	return "integration-worker"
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

func (w *IntegrationWorker) handleTicketTransition(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	var incident models.Incident

	if err := w.db.
		Preload("Tickets").
		First(&incident, "id = ?", job.IncidentID).
		Error; err != nil {
		return err
	}

	// - CHECK ticket exists
	if len(incident.Tickets) == 0 {
		return fmt.Errorf("no ticket found for incident, cannot transition")
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	if job.Metadata == nil {
		return fmt.Errorf("missing metadata in transition job")
	}

	fromVal, ok1 := job.Metadata["from"]
	toVal, ok2 := job.Metadata["to"]

	if !ok1 || !ok2 {
		return fmt.Errorf("invalid transition metadata")
	}

	from, ok1 := fromVal.(string)
	to, ok2 := toVal.(string)

	if !ok1 || !ok2 {
		return fmt.Errorf("invalid metadata types")
	}

	return plugin.OnTransitioned(ctx, &incident, from, to)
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

	case "ticket.update":
		err = w.handleTicketUpdate(jobCtx, job)

	case "ticket.transition":
		err = w.handleTicketTransition(jobCtx, job)

	case "notification.trigger":
		err = w.handleNotificationTrigger(jobCtx, job)

	case "notification.resolve":
		err = w.handleNotificationResolve(jobCtx, job)

	case "actionitem.create":
		err = w.handleActionItemCreate(jobCtx, job)

	case "actionitem.update":
		err = w.handleActionItemUpdate(jobCtx, job)

	case "note.create":
		err = w.handleNoteCreate(jobCtx, job)

	case "rca.approved":
		err = w.handleRCAApproved(jobCtx, job)

	case "rca.level_approved":
		err = w.handleRCALevelApproved(jobCtx, job)

	case "rca.final_approved":
		err = w.handleRCAFinalApproved(jobCtx, job)

	default:
		err = permanentf("unknown job type: %s", job.Type)
	}

	// ------------------------------------------------------------
	// Deferred (handler rescheduled the job itself — not a failure)
	// ------------------------------------------------------------

	if err == errDeferRetry {
		return
	}

	// ------------------------------------------------------------
	// Failure Handling
	// ------------------------------------------------------------

	if err != nil {

		job.Attempts += 1
		job.LastError = err.Error()

		// --------------------------------------------------------
		// Permanent failure or exhausted retries → dead-letter.
		// Permanent errors (malformed metadata, unknown job type) can never
		// succeed, so we fail them immediately rather than retrying.
		// --------------------------------------------------------

		permanent := errors.Is(err, errPermanent)
		if permanent || job.Attempts >= MaxAttempts {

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

			reason := "retries exhausted"
			if permanent {
				reason = "permanent failure (not retried)"
			}
			log.Printf(
				"job dead-lettered (%s): job_id=%s attempts=%d err=%v",
				reason,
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
		slog.Error("failed to fetch incident", "error", err, "incident_id", job.IncidentID)
		return err
	}

	// Idempotency check
	var existing models.Bridge
	err := w.db.
		Where("incident_id = ? AND provider = ?", incident.ID, job.Provider).
		First(&existing).Error

	if err == nil {
		slog.Info("bridge already exists, skipping",
			"incident_id", incident.ID,
			"provider", job.Provider,
		)
		return nil
	}

	plugin, err := w.registry.GetBridgePlugin(job.Provider)
	if err != nil {
		slog.Error("failed to get bridge plugin", "error", err)
		return err
	}

	bridge, err := plugin.CreateBridge(ctx, &incident)
	if err != nil {
		slog.Error("bridge creation failed", "error", err)
		return err
	}

	res := w.db.Create(bridge)

	if res.Error != nil {
		slog.Error("failed to insert bridge",
			"error", res.Error,
			"incident_id", bridge.IncidentID,
			"provider", bridge.Provider,
		)
		return res.Error
	}

	if res.RowsAffected == 0 {
		return fmt.Errorf("bridge insert failed")
	}

	slog.Info("bridge inserted successfully",
		"incident_id", bridge.IncidentID,
		"provider", bridge.Provider,
	)

	return nil
}

func (w *IntegrationWorker) handleTicketUpdate(
	ctx context.Context,
	job *models.IntegrationJob,
) error {

	var incident models.Incident

	if err := w.db.Preload("Tickets").
		First(&incident, "id = ?", job.IncidentID).Error; err != nil {
		return err
	}

	if len(incident.Tickets) == 0 {
		return fmt.Errorf("no jira ticket found")
	}

	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}

	return plugin.OnUpdated(ctx, &incident)
}

func (w *IntegrationWorker) handleNotificationTrigger(
	ctx context.Context,
	job *models.IntegrationJob,
) error {
	var incident models.Incident

	if err := w.db.
		Preload("Bridges").
		First(&incident, "id = ?", job.IncidentID).
		Error; err != nil {
		return err
	}

	// Idempotency guard: never send the on-call notification more than once for
	// an incident, even across retries, deferrals, or multiple worker replicas.
	// Checked via raw SQL to avoid datatypes.JSONMap round-trip ambiguity.
	if w.alreadyNotified(job.IncidentID) {
		return nil
	}

	// If a bridge is still being created for this incident and its meeting URL
	// isn't available yet, re-defer this notification (bounded) so the alert can
	// include the join link. Real event ordering, not a fixed sleep — and only
	// when a bridge is actually in flight.
	if !incidentHasBridgeURL(&incident) && w.bridgeInFlight(job.IncidentID) {
		if deferred, err := w.deferForBridge(job); err != nil {
			return err
		} else if deferred {
			return errDeferRetry
		}
		// Max wait reached — fall through and notify without the bridge URL.
	}

	plugin, err := w.registry.GetNotifierPlugin()
	if err != nil {
		return err
	}

	if job.Provider != "" && job.Provider != plugin.Name() {
		return fmt.Errorf("notification provider mismatch: job=%s registered=%s", job.Provider, plugin.Name())
	}

	result, err := plugin.NotifyOnCall(ctx, &incident)
	if err != nil {
		return err
	}

	return w.updateOnCallMetadata(&incident, map[string]any{
		"status":      "sent",
		"provider":    plugin.Name(),
		"message":     result.Message,
		"dedup_key":   result.DedupKey,
		"notified_at": time.Now().UTC().Format(time.RFC3339),
		"error":       "",
	}, true)
}

// alreadyNotified reports whether the on-call notification has already been sent
// for this incident (metadata.oncall_notify.status == "sent"). Queried via raw
// SQL so the JSONB read is unambiguous regardless of struct round-tripping.
func (w *IntegrationWorker) alreadyNotified(incidentID uuid.UUID) bool {
	var sent bool
	if err := w.db.Raw(
		`SELECT COALESCE(metadata->'oncall_notify'->>'status', '') = 'sent' FROM incidents WHERE id = ?`,
		incidentID,
	).Scan(&sent).Error; err != nil {
		// On a query error, don't block the notification.
		return false
	}
	return sent
}

// incidentHasBridgeURL reports whether any bridge for the incident already has a
// usable join URL.
func incidentHasBridgeURL(incident *models.Incident) bool {
	for _, bridge := range incident.Bridges {
		if bridge.URL != "" {
			return true
		}
	}
	return false
}

// bridgeInFlight reports whether a bridge.create job for the incident is still
// pending or running, i.e. a meeting URL is expected to appear shortly.
func (w *IntegrationWorker) bridgeInFlight(incidentID uuid.UUID) bool {
	var count int64
	err := w.db.
		Model(&models.IntegrationJob{}).
		Where("incident_id = ? AND type = ? AND status IN ?",
			incidentID, "bridge.create", []string{string(models.JobPending), string(models.JobRunning)}).
		Count(&count).Error
	if err != nil {
		// On a query error, don't block the notification.
		return false
	}
	return count > 0
}

// deferForBridge reschedules the notification job to wait for an in-flight
// bridge, up to MaxBridgeWaitAttempts. Returns (true, nil) when it deferred, or
// (false, nil) when the wait budget is exhausted and the caller should notify
// without the bridge URL.
func (w *IntegrationWorker) deferForBridge(job *models.IntegrationJob) (bool, error) {
	// Read the wait counter straight from JSONB. The claim path uses a raw
	// `RETURNING *` scan that does not reliably round-trip jsonb into
	// datatypes.JSONMap, so we must not trust the in-memory job.Metadata.
	var waited int
	if err := w.db.Raw(
		`SELECT COALESCE((metadata->>'bridge_wait_attempts')::int, 0) FROM integration_jobs WHERE id = ?`,
		job.ID,
	).Scan(&waited).Error; err != nil {
		return false, err
	}

	if waited >= MaxBridgeWaitAttempts {
		return false, nil
	}

	// Atomically increment the counter and reschedule. jsonb_set avoids any
	// Go-side serialization ambiguity.
	nextRetry := time.Now().Add(BridgeWaitInterval)
	if err := w.db.Exec(
		`UPDATE integration_jobs
		 SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{bridge_wait_attempts}',
		         to_jsonb(COALESCE((metadata->>'bridge_wait_attempts')::int, 0) + 1)),
		     status = ?, next_retry = ?, updated_at = ?
		 WHERE id = ?`,
		models.JobPending, nextRetry, time.Now(), job.ID,
	).Error; err != nil {
		return false, err
	}

	log.Printf(
		"notification deferred for bridge: job_id=%s attempt=%d/%d retry_at=%v",
		job.ID, waited+1, MaxBridgeWaitAttempts, nextRetry,
	)
	return true, nil
}

func (w *IntegrationWorker) handleNotificationResolve(
	ctx context.Context,
	job *models.IntegrationJob,
) error {
	var incident models.Incident

	if err := w.db.
		Preload("Bridges").
		First(&incident, "id = ?", job.IncidentID).
		Error; err != nil {
		return err
	}

	plugin, err := w.registry.GetNotifierPlugin()
	if err != nil {
		return err
	}

	if job.Provider != "" && job.Provider != plugin.Name() {
		return fmt.Errorf("notification provider mismatch: job=%s registered=%s", job.Provider, plugin.Name())
	}

	resolver, ok := plugin.(onCallResolver)
	if !ok {
		return fmt.Errorf("notification provider %s does not support resolve", plugin.Name())
	}

	result, err := resolver.ResolveOnCall(ctx, &incident)
	if err != nil {
		return err
	}

	return w.updateOnCallMetadata(&incident, map[string]any{
		"resolve_status":    "sent",
		"resolve_message":   result.Message,
		"resolve_dedup_key": result.DedupKey,
		"resolved_at":       time.Now().UTC().Format(time.RFC3339),
		"resolve_error":     "",
	}, false)
}

func (w *IntegrationWorker) updateOnCallMetadata(
	incident *models.Incident,
	values map[string]any,
	markNotified bool,
) error {
	metadata := incident.Metadata
	if metadata == nil {
		metadata = datatypes.JSONMap{}
	}

	oncall, _ := metadata["oncall_notify"].(map[string]any)
	if oncall == nil {
		oncall = map[string]any{}
	}

	for key, value := range values {
		oncall[key] = value
	}

	metadata["oncall_notify"] = oncall

	updates := map[string]any{
		"metadata": metadata,
	}

	if markNotified {
		notifiedAt := time.Now().UTC()
		updates["on_call_notified_at"] = &notifiedAt
	}

	return w.db.Model(incident).Updates(updates).Error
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

// handleRCAApproved posts the single-level (legacy) approved-RCA Jira comment.
func (w *IntegrationWorker) handleRCAApproved(ctx context.Context, job *models.IntegrationJob) error {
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
	incident, err := w.loadIncidentWithTickets(rca.IncidentID)
	if err != nil {
		return err
	}
	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}
	if err := plugin.OnRCAApproved(ctx, incident, &rca); err != nil {
		return err
	}
	return w.updateFinalCommentMetadata(incident)
}

// jiraLevelCommenter is the subset of the Jira plugin used for hierarchical RCA
// comments. Type-asserted at call time so the shared TicketingPlugin interface
// (and other implementers) need not change.
type jiraLevelCommenter interface {
	OnRCALevelApproved(ctx context.Context, incident *models.Incident, rca *models.RCA, approverName, approverEmail string, wasEdited, hasNextLevel bool) error
	OnRCAFinalApproved(ctx context.Context, incident *models.Incident, rca *models.RCA) error
}

func (w *IntegrationWorker) handleRCALevelApproved(ctx context.Context, job *models.IntegrationJob) error {
	if job.Metadata == nil {
		return fmt.Errorf("missing metadata in rca.level_approved job")
	}
	var rca models.RCA
	if err := w.db.Where("incident_id = ?", job.IncidentID).First(&rca).Error; err != nil {
		return err
	}

	var level int
	if lvlVal, ok := job.Metadata["level"]; ok {
		switch v := lvlVal.(type) {
		case float64:
			level = int(v)
		case int:
			level = v
		case int64:
			level = int(v)
		}
	}
	if level <= 0 {
		return fmt.Errorf("missing or invalid level in rca.level_approved job metadata")
	}

	var approval models.RCALevelApproval
	if err := w.db.Where("incident_id = ? AND level = ?", job.IncidentID, level).First(&approval).Error; err != nil {
		return err
	}
	if approval.CommentPostedAt != nil {
		return nil
	}

	incident, err := w.loadIncidentWithTickets(job.IncidentID)
	if err != nil {
		return err
	}
	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}
	commenter, ok := plugin.(jiraLevelCommenter)
	if !ok {
		return fmt.Errorf("ticketing plugin does not support level comments")
	}
	approverName, _ := job.Metadata["approver_name"].(string)
	approverEmail, _ := job.Metadata["approved_by"].(string)
	wasEdited, _ := job.Metadata["was_edited"].(bool)
	hasNextLevel, _ := job.Metadata["has_next_level"].(bool)
	if err := commenter.OnRCALevelApproved(ctx, incident, &rca, approverName, approverEmail, wasEdited, hasNextLevel); err != nil {
		return err
	}

	now := time.Now().UTC()
	return w.db.Model(&approval).Update("comment_posted_at", &now).Error
}

func (w *IntegrationWorker) handleRCAFinalApproved(ctx context.Context, job *models.IntegrationJob) error {
	var rca models.RCA
	if err := w.db.Where("incident_id = ?", job.IncidentID).First(&rca).Error; err != nil {
		return err
	}
	if w.finalCommentPosted(job.IncidentID) {
		return nil
	}
	incident, err := w.loadIncidentWithTickets(job.IncidentID)
	if err != nil {
		return err
	}
	plugin, err := w.registry.GetTicketingPlugin()
	if err != nil {
		return err
	}
	commenter, ok := plugin.(jiraLevelCommenter)
	if !ok {
		return fmt.Errorf("ticketing plugin does not support final RCA comments")
	}
	if err := commenter.OnRCAFinalApproved(ctx, incident, &rca); err != nil {
		return err
	}
	return w.updateFinalCommentMetadata(incident)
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

func (w *IntegrationWorker) loadIncidentWithTickets(incidentID uuid.UUID) (*models.Incident, error) {
	var incident models.Incident
	if err := w.db.Preload("Tickets").First(&incident, "id = ?", incidentID).Error; err != nil {
		return nil, err
	}
	return &incident, nil
}

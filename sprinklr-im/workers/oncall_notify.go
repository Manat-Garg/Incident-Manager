package workers

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	defaultNotifyIntervalSeconds = 10
	defaultNotifyLookbackMinutes = 60
	maxNotifyAttempts            = 3
)

type OnCallNotifier struct {
	db       *gorm.DB
	notifier plugins.NotifierPlugin
	interval time.Duration
	lookback time.Duration
	terminal map[string]bool
}

type onCallResolver interface {
	ResolveOnCall(ctx context.Context, incident *models.Incident) (*plugins.NotificationResult, error)
}

func NewOnCallNotifier(db *gorm.DB, notifier plugins.NotifierPlugin) *OnCallNotifier {
	intervalSeconds := readIntEnv("ONCALL_NOTIFY_POLL_SECONDS", defaultNotifyIntervalSeconds)
	lookbackMinutes := readIntEnv("ONCALL_NOTIFY_LOOKBACK_MINUTES", defaultNotifyLookbackMinutes)
	return &OnCallNotifier{
		db:       db,
		notifier: notifier,
		interval: time.Duration(intervalSeconds) * time.Second,
		lookback: time.Duration(lookbackMinutes) * time.Minute,
		terminal: terminalStatesFromWorkflow(),
	}
}

func (w *OnCallNotifier) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *OnCallNotifier) process(ctx context.Context) {
	since := time.Now().Add(-w.lookback)

	var incidents []models.Incident
	if err := w.db.
		Where("created_at >= ? AND on_call_notified_at IS NULL", since).
		Order("created_at ASC").
		Limit(100).
		Find(&incidents).Error; err != nil {
		slog.ErrorContext(ctx, "On-call notifier query failed", "error", err)
		return
	}

	for i := range incidents {
		incident := &incidents[i]
		status, attempts := notificationState(incident.Metadata)
		if status == "sent" || attempts >= maxNotifyAttempts {
			continue
		}

		attempts++
		provider := w.notifier.Name()
		result, err := w.notifier.NotifyOnCall(ctx, incident)
		if err != nil {
			slog.ErrorContext(ctx, "On-call notify failed",
				"incident_id", incident.ID,
				"provider", provider,
				"error", err,
			)
			w.updateNotificationState(incident, "failed", provider, attempts, "", err.Error())
			continue
		}

		slog.InfoContext(ctx, "On-call notify sent",
			"incident_id", incident.ID,
			"provider", provider,
			"status", result.Status,
			"dedup_key", result.DedupKey,
		)
		w.updateNotificationState(incident, "sent", provider, attempts, result.Message, "")
	}

	w.processResolutions(ctx)
}

func (w *OnCallNotifier) processResolutions(ctx context.Context) {
	resolver, ok := w.notifier.(onCallResolver)
	if !ok {
		return
	}

	since := time.Now().Add(-w.lookback)
	terminalStates := terminalStatesFromMap(w.terminal)

	var incidents []models.Incident
	if err := w.db.
		Where("current_state IN ? AND on_call_notified_at IS NOT NULL AND updated_at >= ?", terminalStates, since).
		Order("updated_at ASC").
		Limit(100).
		Find(&incidents).Error; err != nil {
		slog.ErrorContext(ctx, "On-call notifier resolve query failed", "error", err)
		return
	}

	for i := range incidents {
		incident := &incidents[i]
		if !isTerminalState(incident.CurrentState, w.terminal) {
			continue
		}

		status, _ := notificationState(incident.Metadata)
		if status != "sent" {
			continue
		}

		resolveStatus, resolveAttempts := resolveState(incident.Metadata)
		if resolveStatus == "sent" || resolveAttempts >= maxNotifyAttempts {
			continue
		}

		resolveAttempts++
		provider := w.notifier.Name()
		result, err := resolver.ResolveOnCall(ctx, incident)
		if err != nil {
			slog.ErrorContext(ctx, "On-call resolve failed",
				"incident_id", incident.ID,
				"provider", provider,
				"error", err,
			)
			w.updateResolveState(incident, "failed", resolveAttempts, "", err.Error())
			continue
		}

		slog.InfoContext(ctx, "On-call resolve sent",
			"incident_id", incident.ID,
			"provider", provider,
			"status", result.Status,
			"dedup_key", result.DedupKey,
		)
		w.updateResolveState(incident, "sent", resolveAttempts, result.Message, "")
	}
}

func (w *OnCallNotifier) updateNotificationState(
	incident *models.Incident,
	status string,
	provider string,
	attempts int,
	message string,
	errText string,
) {
	metadata := incident.Metadata
	if metadata == nil {
		metadata = datatypes.JSONMap{}
	}

	oncall, _ := metadata["oncall_notify"].(map[string]any)
	if oncall == nil {
		oncall = map[string]any{}
	}

	oncall["status"] = status
	oncall["provider"] = provider
	oncall["attempts"] = attempts
	oncall["message"] = message
	oncall["error"] = errText
	oncall["notified_at"] = time.Now().UTC().Format(time.RFC3339)

	metadata["oncall_notify"] = oncall

	updates := map[string]any{
		"metadata": metadata,
	}
	if status == "sent" {
		notifiedAt := time.Now().UTC()
		updates["on_call_notified_at"] = &notifiedAt
	}

	if err := w.db.Model(incident).Updates(updates).Error; err != nil {
		slog.Error("On-call notify metadata update failed",
			"incident_id", incident.ID,
			"error", err,
		)
	}
}

func (w *OnCallNotifier) updateResolveState(
	incident *models.Incident,
	status string,
	attempts int,
	message string,
	errText string,
) {
	metadata := incident.Metadata
	if metadata == nil {
		metadata = datatypes.JSONMap{}
	}

	oncall, _ := metadata["oncall_notify"].(map[string]any)
	if oncall == nil {
		oncall = map[string]any{}
	}

	oncall["resolve_status"] = status
	oncall["resolve_attempts"] = attempts
	oncall["resolve_message"] = message
	oncall["resolve_error"] = errText
	if status == "sent" {
		oncall["resolved_at"] = time.Now().UTC().Format(time.RFC3339)
	}

	metadata["oncall_notify"] = oncall

	updates := map[string]any{
		"metadata": metadata,
	}

	if err := w.db.Model(incident).Updates(updates).Error; err != nil {
		slog.Error("On-call resolve metadata update failed",
			"incident_id", incident.ID,
			"error", err,
		)
	}
}

func notificationState(metadata map[string]any) (string, int) {
	if metadata == nil {
		return "", 0
	}

	raw, ok := metadata["oncall_notify"].(map[string]any)
	if !ok {
		return "", 0
	}

	status, _ := raw["status"].(string)
	attempts := 0
	if value, ok := raw["attempts"].(float64); ok {
		attempts = int(value)
	}

	return status, attempts
}

func resolveState(metadata map[string]any) (string, int) {
	if metadata == nil {
		return "", 0
	}

	raw, ok := metadata["oncall_notify"].(map[string]any)
	if !ok {
		return "", 0
	}

	status, _ := raw["resolve_status"].(string)
	attempts := 0
	if value, ok := raw["resolve_attempts"].(float64); ok {
		attempts = int(value)
	}

	return status, attempts
}

func isTerminalState(state string, terminal map[string]bool) bool {
	normalized := strings.ToLower(strings.TrimSpace(state))
	return terminal[normalized]
}

func terminalStatesFromWorkflow() map[string]bool {
	terminal := map[string]bool{}

	wf := wfconfig.GetWorkflow()
	if wf == nil {
		terminal["resolved"] = true
		terminal["closed"] = true
		return terminal
	}

	for _, state := range wf.States {
		if state.IsTerminal {
			name := strings.ToLower(strings.TrimSpace(state.Name))
			if name != "" {
				terminal[name] = true
			}
		}
	}

	if len(terminal) == 0 {
		terminal["resolved"] = true
		terminal["closed"] = true
	}

	return terminal
}

func terminalStatesFromMap(terminal map[string]bool) []string {
	states := make([]string, 0, len(terminal))
	for state := range terminal {
		states = append(states, state)
	}
	if len(states) == 0 {
		return []string{"resolved", "closed"}
	}
	return states
}

func readIntEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

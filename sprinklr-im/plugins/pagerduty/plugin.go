package pagerduty

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
)

// Plugin is the PagerDuty notifier plugin implementation.
type Plugin struct {
	cfg    *Config
	client *Client
}

// NewPlugin creates a new PagerDuty notifier plugin.
func NewPlugin(cfg *Config) *Plugin {
	if cfg.RoutingKey == "" {
		slog.Warn("PagerDuty routing key is empty; notifications will fail at runtime",
			"env_var", "PAGERDUTY_ROUTING_KEY",
		)
	}

	slog.Info("PagerDuty plugin initialization",
		"routing_key_configured", cfg.RoutingKey != "",
		"api_base_url", cfg.APIBaseURL,
		"source", cfg.Source,
	)

	return &Plugin{cfg: cfg, client: NewClient(cfg)}
}

// Name returns the plugin provider name.
func (p *Plugin) Name() string {
	return "pagerduty"
}

// NotifyOnCall triggers a PagerDuty alert for the incident.
func (p *Plugin) NotifyOnCall(ctx context.Context, incident *models.Incident) (*plugins.NotificationResult, error) {
	if p.cfg.RoutingKey == "" {
		return nil, errors.New("pagerduty routing key missing")
	}

	dedupKey := dedupKeyForIncident(incident)
	customDetails := customDetailsForIncident(incident)

	req := eventRequest{
		RoutingKey:  p.cfg.RoutingKey,
		EventAction: "trigger",
		DedupKey:    dedupKey,
		Payload: eventPayload{
			Summary:       incidentSummary(incident),
			Source:        p.cfg.Source,
			Severity:      mapSeverity(incident.Severity),
			Component:     incident.Service,
			Group:         incident.Team,
			Class:         "incident",
			CustomDetails: customDetails,
		},
	}

	resp, err := p.client.Trigger(ctx, req)
	if err != nil {
		return nil, err
	}

	return &plugins.NotificationResult{
		Provider: p.Name(),
		Status:   resp.Status,
		Message:  resp.Message,
		DedupKey: resp.DedupKey,
	}, nil
}

// ResolveOnCall resolves a PagerDuty alert for the incident.
func (p *Plugin) ResolveOnCall(ctx context.Context, incident *models.Incident) (*plugins.NotificationResult, error) {
	if p.cfg.RoutingKey == "" {
		return nil, errors.New("pagerduty routing key missing")
	}

	dedupKey := dedupKeyForIncident(incident)
	customDetails := customDetailsForIncident(incident)

	req := eventRequest{
		RoutingKey:  p.cfg.RoutingKey,
		EventAction: "resolve",
		DedupKey:    dedupKey,
		Payload: eventPayload{
			Summary:       incidentSummary(incident),
			Source:        p.cfg.Source,
			Severity:      mapSeverity(incident.Severity),
			Component:     incident.Service,
			Group:         incident.Team,
			Class:         "incident",
			CustomDetails: customDetails,
		},
	}

	resp, err := p.client.Trigger(ctx, req)
	if err != nil {
		return nil, err
	}

	return &plugins.NotificationResult{
		Provider: p.Name(),
		Status:   resp.Status,
		Message:  resp.Message,
		DedupKey: resp.DedupKey,
	}, nil
}

func incidentSummary(incident *models.Incident) string {
	if incident.DisplayID != "" {
		return incident.Title + " (" + incident.DisplayID + ")"
	}
	return incident.Title
}

func dedupKeyForIncident(incident *models.Incident) string {
	dedupKey := incident.DisplayID
	if dedupKey == "" {
		dedupKey = incident.ID.String()
	}
	return dedupKey
}

func customDetailsForIncident(incident *models.Incident) map[string]any {
	customDetails := map[string]any{
		"incident_id":   incident.ID.String(),
		"display_id":    incident.DisplayID,
		"title":         incident.Title,
		"description":   incident.Description,
		"service":       incident.Service,
		"team":          incident.Team,
		"workflow_name": incident.WorkflowName,
		"current_state": incident.CurrentState,
	}

	if incident.CustomerID != nil {
		customDetails["customer_id"] = *incident.CustomerID
	}

	if region := regionFromMetadata(incident.Metadata); region != "" {
		customDetails["region"] = region
	}

	return customDetails
}

func mapSeverity(severity string) string {
	normalized := strings.ToLower(strings.TrimSpace(severity))
	switch normalized {
	case "sev0", "sev1", "p0", "p1", "critical":
		return "critical"
	case "sev2", "p2", "high":
		return "error"
	case "sev3", "p3", "medium":
		return "warning"
	case "sev4", "p4", "low", "info":
		return "info"
	default:
		return "warning"
	}
}

func regionFromMetadata(metadata map[string]any) string {
	if metadata == nil {
		return ""
	}

	if value, ok := metadata["region"].(string); ok {
		return value
	}

	if value, ok := metadata["regions"].([]any); ok && len(value) > 0 {
		if region, ok := value[0].(string); ok {
			return region
		}
	}

	if ext, ok := metadata["extended_details"].(map[string]any); ok {
		if region, ok := ext["region"].(string); ok {
			return region
		}
		if regions, ok := ext["regions"].([]any); ok && len(regions) > 0 {
			if region, ok := regions[0].(string); ok {
				return region
			}
		}
	}

	return ""
}

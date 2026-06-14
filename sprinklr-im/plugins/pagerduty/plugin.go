package pagerduty

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
)

const servicesCacheTTL = 5 * time.Minute

// Plugin is the PagerDuty notifier plugin implementation.
type Plugin struct {
	cfg    *Config
	client *Client

	servicesMu        sync.Mutex
	servicesCache     []string
	servicesCachedAt  time.Time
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

// ListServices fetches all service names from the PagerDuty REST API.
// Results are cached for servicesCacheTTL to avoid crawling PagerDuty on every form load.
// Implements plugins.ServiceDiscoveryPlugin.
func (p *Plugin) ListServices(ctx context.Context) ([]string, error) {
	if p.cfg.APIToken == "" {
		return []string{}, nil
	}

	p.servicesMu.Lock()
	defer p.servicesMu.Unlock()

	if p.servicesCache != nil && time.Since(p.servicesCachedAt) < servicesCacheTTL {
		return p.servicesCache, nil
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	const limit = 100
	offset := 0
	var names []string

	for {
		url := fmt.Sprintf("https://api.pagerduty.com/services?limit=%d&offset=%d", limit, offset)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create PagerDuty request: %w", err)
		}
		req.Header.Set("Accept", "application/vnd.pagerduty+json;version=2")
		req.Header.Set("Authorization", "Token token="+p.cfg.APIToken)

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("PagerDuty services request failed: %w", err)
		}

		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("failed to read PagerDuty response: %w", readErr)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("PagerDuty services request failed: status=%d body=%s", resp.StatusCode, string(body))
		}

		var parsed struct {
			Services []struct {
				Name string `json:"name"`
			} `json:"services"`
			More bool `json:"more"`
		}
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("failed to decode PagerDuty services response: %w", err)
		}

		for _, s := range parsed.Services {
			names = append(names, s.Name)
		}

		if !parsed.More || len(parsed.Services) == 0 {
			break
		}
		offset += limit
	}

	p.servicesCache = names
	p.servicesCachedAt = time.Now()

	return names, nil
}

func incidentSummary(incident *models.Incident) string {
	base := incident.Title
	if incident.DisplayID != "" {
		base = incident.Title + " (" + incident.DisplayID + ")"
	}
	for _, bridge := range incident.Bridges {
		if bridge.URL != "" {
			return base + " | Bridge: " + bridge.URL
		}
	}
	return base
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

	// Include the Teams bridge meeting URL so responders can join directly from the PagerDuty alert.
	for _, bridge := range incident.Bridges {
		if bridge.URL != "" {
			customDetails["bridge_url"] = bridge.URL
			customDetails["bridge_provider"] = bridge.Provider
			break
		}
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

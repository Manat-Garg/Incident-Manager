package directory

import (
	"context"
	"log/slog"

	"github.com/sprinklr/im-core/plugins"
)

// Plugin is the Entra ID Directory plugin implementation.
// It provides user and group discovery from the Authentication Entra ID tenant.
type Plugin struct {
	cfg         *Config
	graphClient *GraphClient
}

// NewPlugin creates a new Entra ID Directory plugin.
func NewPlugin(cfg *Config) *Plugin {
	slog.Debug("Directory plugin initialization",
		"tenant_id", cfg.TenantID,
		"client_id", cfg.ClientID,
		"client_secret_configured", cfg.ClientSecret != "",
		"graph_scopes", cfg.GraphScopes,
		"graph_api_base_url", cfg.GraphAPIBaseURL,
	)
	return &Plugin{
		cfg:         cfg,
		graphClient: NewGraphClient(cfg),
	}
}

// SearchUsers searches for users in the Entra ID tenant.
func (p *Plugin) SearchUsers(ctx context.Context, query string) ([]plugins.DirectoryUser, error) {
	slog.DebugContext(ctx, "directory plugin: search users started",
		"query", query,
	)
	slog.InfoContext(ctx, "directory plugin: search users started",
		"query_length", len(query),
	)

	graphUsers, err := p.graphClient.SearchUsers(ctx, query)
	if err != nil {
		slog.ErrorContext(ctx, "directory plugin: search users failed",
			"query_length", len(query),
			"error", err,
		)
		return nil, err
	}

	results := make([]plugins.DirectoryUser, 0, len(graphUsers))
	for _, u := range graphUsers {
		email := u.Mail
		if email == "" {
			email = u.UPN
		}

		results = append(results, plugins.DirectoryUser{
			ID:          u.ID,
			DisplayName: u.DisplayName,
			Email:       email,
			UPN:         u.UPN,
		})
	}

	slog.InfoContext(ctx, "directory plugin: search users completed",
		"query_length", len(query),
		"result_count", len(results),
	)

	return results, nil
}

// GetUser retrieves a single user by ID.
func (p *Plugin) GetUser(ctx context.Context, userID string) (*plugins.DirectoryUser, error) {
	slog.InfoContext(ctx, "directory plugin: get user started",
		"user_id", userID,
	)

	graphUser, err := p.graphClient.GetUser(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "directory plugin: get user failed",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	email := graphUser.Mail
	if email == "" {
		email = graphUser.UPN
	}

	user := &plugins.DirectoryUser{
		ID:          graphUser.ID,
		DisplayName: graphUser.DisplayName,
		Email:       email,
		UPN:         graphUser.UPN,
	}

	slog.InfoContext(ctx, "directory plugin: get user completed",
		"user_id", userID,
		"email", email,
	)

	return user, nil
}

// SearchGroups searches for groups in the Entra ID tenant.
func (p *Plugin) SearchGroups(ctx context.Context, query string) ([]plugins.DirectoryGroup, error) {
	slog.DebugContext(ctx, "directory plugin: search groups started",
		"query", query,
	)
	slog.InfoContext(ctx, "directory plugin: search groups started",
		"query_length", len(query),
	)

	graphGroups, err := p.graphClient.SearchGroups(ctx, query)
	if err != nil {
		slog.ErrorContext(ctx, "directory plugin: search groups failed",
			"query_length", len(query),
			"error", err,
		)
		return nil, err
	}

	results := make([]plugins.DirectoryGroup, 0, len(graphGroups))
	for _, g := range graphGroups {
		results = append(results, plugins.DirectoryGroup{
			ID:          g.ID,
			DisplayName: g.DisplayName,
			Mail:        g.Mail,
		})
	}

	slog.InfoContext(ctx, "directory plugin: search groups completed",
		"query_length", len(query),
		"result_count", len(results),
	)

	return results, nil
}

// GetGroupMembers retrieves all members of a specific group.
func (p *Plugin) GetGroupMembers(ctx context.Context, groupID string) ([]plugins.DirectoryUser, error) {
	slog.InfoContext(ctx, "directory plugin: get group members started",
		"group_id", groupID,
	)

	graphMembers, err := p.graphClient.GetGroupMembers(ctx, groupID)
	if err != nil {
		slog.ErrorContext(ctx, "directory plugin: get group members failed",
			"group_id", groupID,
			"error", err,
		)
		return nil, err
	}

	results := make([]plugins.DirectoryUser, 0, len(graphMembers))
	for _, m := range graphMembers {
		// Only include user objects (skip other groups, devices, etc.)
		if m.ODataType != "#microsoft.graph.user" {
			continue
		}

		email := m.Mail
		if email == "" {
			email = m.UPN
		}

		results = append(results, plugins.DirectoryUser{
			ID:          m.ID,
			DisplayName: m.DisplayName,
			Email:       email,
			UPN:         m.UPN,
		})
	}

	slog.InfoContext(ctx, "directory plugin: get group members completed",
		"group_id", groupID,
		"member_count", len(results),
	)

	return results, nil
}

package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/sprinklr/im-core/plugins"
)

const minQueryLength = 2
const maxQueryLength = 100

type UserSearchService struct {
	usersPlugin plugins.UsersPlugin
}

func NewUserSearchService(usersPlugin plugins.UsersPlugin) *UserSearchService {
	return &UserSearchService{
		usersPlugin: usersPlugin,
	}
}

func (s *UserSearchService) SearchUsers(ctx context.Context, query string) ([]plugins.UserInfo, error) {
	start := time.Now()

	slog.InfoContext(ctx, "user search service: validating query",
		"query_length", len(query),
	)

	if len(query) < minQueryLength {
		return nil, errors.New("search query must be at least 2 characters")
	}

	if len(query) > maxQueryLength {
		return nil, errors.New("search query exceeds maximum length")
	}

	slog.DebugContext(ctx, "user search service: calling users plugin",
		"query", query,
	)

	results, err := s.usersPlugin.SearchUsers(ctx, query)
	duration := time.Since(start)

	if err != nil {
		slog.ErrorContext(ctx, "user search service: users plugin failed",
			"query", query,
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
		return nil, err
	}

	slog.DebugContext(ctx, "user search service: search complete",
		"query", query,
		"result_count", len(results),
		"duration_ms", duration.Milliseconds(),
	)

	if results == nil {
		return []plugins.UserInfo{}, nil
	}

	return results, nil
}

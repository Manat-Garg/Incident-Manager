package plugins

import "context"

// UserInfo represents a normalized user result from directory search.
type UserInfo struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
}

// UsersPlugin defines the interface for searching users in a directory.
type UsersPlugin interface {
	SearchUsers(ctx context.Context, query string) ([]UserInfo, error)
}

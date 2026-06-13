package plugins

import "context"

// DirectoryUser represents a normalized user result from directory search.
type DirectoryUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	UPN         string `json:"upn"`
}

// DirectoryGroup represents a normalized group result from directory search.
type DirectoryGroup struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Mail        string `json:"mail"`
	MemberCount int    `json:"memberCount"`
}

// DirectoryPlugin defines the interface for directory operations
// against the Authentication Entra ID tenant.
// It coexists with legacy UsersPlugin and local bridge groups during migration.
type DirectoryPlugin interface {
	// SearchUsers searches for users in the Entra ID tenant.
	SearchUsers(ctx context.Context, query string) ([]DirectoryUser, error)

	// GetUser retrieves a single user by ID.
	GetUser(ctx context.Context, userID string) (*DirectoryUser, error)

	// SearchGroups searches for groups in the Entra ID tenant.
	SearchGroups(ctx context.Context, query string) ([]DirectoryGroup, error)

	// GetGroupMembers retrieves all members of a specific group.
	GetGroupMembers(ctx context.Context, groupID string) ([]DirectoryUser, error)
}

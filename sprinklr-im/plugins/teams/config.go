package teams

import "os"

// Config contains configuration for the Microsoft Teams bridge plugin.
type Config struct {
	TenantID             string
	ClientID             string
	ClientSecret         string
	GraphScopes          string
	GraphAPIBaseURL      string
	TokenEndpointBaseURL string
}

// NewConfig creates a new Teams plugin configuration.
func NewConfig(tenantID, clientID, clientSecret string) *Config {
	return &Config{
		TenantID:             tenantID,
		ClientID:             clientID,
		ClientSecret:         clientSecret,
		GraphScopes:          defaultGraphScopes(),
		GraphAPIBaseURL:      "https://graph.microsoft.com/v1.0",
		TokenEndpointBaseURL: "https://login.microsoftonline.com",
	}
}

// LoadConfigFromEnv loads Teams plugin configuration from environment variables.
func LoadConfigFromEnv() *Config {
	return &Config{
		TenantID:             os.Getenv("TEAMS_TENANT_ID"),
		ClientID:             os.Getenv("TEAMS_CLIENT_ID"),
		ClientSecret:         os.Getenv("TEAMS_CLIENT_SECRET"),
		GraphScopes:          graphScopesFromEnv(),
		GraphAPIBaseURL:      "https://graph.microsoft.com/v1.0",
		TokenEndpointBaseURL: "https://login.microsoftonline.com",
	}
}

func graphScopesFromEnv() string {
	if scopes := os.Getenv("TEAMS_GRAPH_SCOPES"); scopes != "" {
		return scopes
	}
	return defaultGraphScopes()
}

func defaultGraphScopes() string {
	return "https://graph.microsoft.com/OnlineMeetings.ReadWrite"
}

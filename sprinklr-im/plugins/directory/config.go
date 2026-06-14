package directory

import "os"

// Config contains configuration for the Entra ID Directory plugin.
// This uses the Authentication Entra ID tenant, not the Teams tenant.
type Config struct {
	TenantID             string
	ClientID             string
	ClientSecret         string
	GraphScopes          string
	GraphAPIBaseURL      string
	TokenEndpointBaseURL string
}

// LoadConfigFromEnv loads Directory plugin configuration from environment variables.
// Directory uses explicit credentials for the Authentication Entra ID tenant.
func LoadConfigFromEnv() *Config {
	return &Config{
		TenantID:             getEnv("TENANT_ID", ""),
		ClientID:             getEnv("API_CLIENT_ID", ""),
		ClientSecret:         getEnv("CLIENT_SECRET", ""),
		GraphScopes:          getEnv("TEAMS_GRAPH_SCOPE", "https://graph.microsoft.com/.default"),
		GraphAPIBaseURL:      getEnv("TEAMS_GRAPH_BASE_URL", "https://graph.microsoft.com/v1.0"),
		TokenEndpointBaseURL: "https://login.microsoftonline.com",
	}
}

func (c *Config) IsConfigured() bool {
	return c != nil && c.TenantID != "" && c.ClientID != "" && c.ClientSecret != ""
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

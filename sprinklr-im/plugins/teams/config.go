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
	OrganizerID          string
}

// LoadConfigFromEnv loads Teams plugin configuration from NEW env variables
func LoadConfigFromEnv() *Config {
	return &Config{
		TenantID:             getEnv("TEAMS_TENANT_ID", ""),
		ClientID:             getEnv("TEAMS_CLIENT_ID", ""),
		ClientSecret:         getEnv("TEAMS_CLIENT_SECRET", ""),
		GraphScopes:          getEnv("TEAMS_GRAPH_SCOPE", "https://graph.microsoft.com/.default"),
		GraphAPIBaseURL:      getEnv("TEAMS_GRAPH_BASE_URL", "https://graph.microsoft.com/v1.0"),
		TokenEndpointBaseURL: "https://login.microsoftonline.com",
		OrganizerID:          getEnv("TEAMS_ORGANIZER_ID", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

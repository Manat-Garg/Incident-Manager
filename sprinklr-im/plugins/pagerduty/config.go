package pagerduty

import "os"

// Config contains configuration for the PagerDuty notifier plugin.
type Config struct {
	RoutingKey string
	APIBaseURL string
	Source     string
	APIToken   string
}

// LoadConfigFromEnv loads PagerDuty config from environment variables.
func LoadConfigFromEnv() *Config {
	return &Config{
		RoutingKey: os.Getenv("PAGERDUTY_ROUTING_KEY"),
		APIBaseURL: envOrDefault("PAGERDUTY_API_BASE_URL", "https://events.pagerduty.com"),
		Source:     envOrDefault("PAGERDUTY_SOURCE", "sprinklr-im"),
		APIToken:   os.Getenv("PAGERDUTY_API_TOKEN"),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

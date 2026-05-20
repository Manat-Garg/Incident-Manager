package jira

import (
	"os"

	"gopkg.in/yaml.v3"
)

type JiraTemplateConfig struct {
	Template string `yaml:"template"`
}

func LoadTemplateConfig(path string) (*JiraTemplateConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return ParseTemplateConfig(data)
}

func ParseTemplateConfig(data []byte) (*JiraTemplateConfig, error) {
	var cfg JiraTemplateConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

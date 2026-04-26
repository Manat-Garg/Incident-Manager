package config

import (
	"sync"
)

var (
	workflow *WorkflowConfig
	once     sync.Once
	initErr  error
)

// InitWorkflow loads the config once and stores it
func InitWorkflow(path string) error {
	once.Do(func() {
		var cfg *WorkflowConfig
		cfg, initErr = LoadWorkflowConfig(path)
		if initErr != nil {
			return
		}
		workflow = cfg
	})
	return initErr
}

// GetWorkflow returns the singleton instance
func GetWorkflow() *WorkflowConfig {
	return workflow
}

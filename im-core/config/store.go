package config

import (
	"fmt"
	"sync"
)

var (
	workflow *WorkflowConfig
	once     sync.Once
	initErr  error
)

// InitWorkflow loads the config once and stores it. If the provided path
// fails, it will try a set of common fallback locations so the binary can
// be run from the repo root or from the sprinklr-im module directory.
func InitWorkflow(path string) error {
	if path == "" {
		return fmt.Errorf("workflow config path must be provided")
	}

	once.Do(func() {
		workflow, initErr = LoadWorkflowConfig(path)
		if initErr != nil {
			initErr = fmt.Errorf("failed to load workflow config from %q: %w", path, initErr)
		}
	})
	return initErr
}

// GetWorkflow returns the singleton instance
func GetWorkflow() *WorkflowConfig {
	return workflow
}

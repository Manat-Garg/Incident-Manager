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

/* ---------- Form Options ---------- */

var (
	// FormOptions is exported for test injection. Use InitFormOptions in production.
	FormOptions *FormOptionsConfig
	foOnce      sync.Once
	foInitErr   error
)

func validateFormOptions(cfg *FormOptionsConfig) error {
	type categoryInfo struct {
		name  string
		cat   FormOptionsCategory
	}

	categories := []categoryInfo{
		{"services", cfg.Services},
		{"teams", cfg.Teams},
		{"severities", cfg.Severities},
		{"customers", cfg.Customers},
		{"environments", cfg.Environments},
		{"regions", cfg.Regions},
		{"sources", cfg.Sources},
		{"causes", cfg.Causes},
		{"solutions", cfg.Solutions},
		{"components", cfg.Components},
		{"stakeholders", cfg.Stakeholders},
	}

	for _, c := range categories {
		if len(c.cat.Values) == 0 {
			return fmt.Errorf("form options: category %q has no values", c.name)
		}

		seen := make(map[string]bool)
		for i, v := range c.cat.Values {
			if v.Key == "" {
				return fmt.Errorf("form options: category %q entry %d has empty key", c.name, i+1)
			}
			if v.Label == "" {
				return fmt.Errorf("form options: category %q entry %q has empty label", c.name, v.Key)
			}
			if seen[v.Key] {
				return fmt.Errorf("form options: category %q has duplicate key %q", c.name, v.Key)
			}
			seen[v.Key] = true
		}
	}

	return nil
}

// InitFormOptions loads the form options config once and stores it.
func InitFormOptions(path string) error {
	if path == "" {
		return fmt.Errorf("form options config path must be provided")
	}

	foOnce.Do(func() {
		cfg, err := LoadFormOptionsConfig(path)
		if err != nil {
			foInitErr = fmt.Errorf("failed to load form options config from %q: %w", path, err)
			return
		}

		if err := validateFormOptions(cfg); err != nil {
			foInitErr = fmt.Errorf("form options validation failed: %w", err)
			return
		}

		FormOptions = cfg
	})

	return foInitErr
}

// GetFormOptions returns the form options singleton.
func GetFormOptions() *FormOptionsConfig {
	return FormOptions
}

package api

import (
	"strings"

	wfconfig "github.com/sprinklr/im-core/config"
)

// TerminalStateMap returns a map of lowercase terminal state names derived from
// the loaded workflow config. Falls back to {"resolved": true, "closed": true}
// if the config is not yet initialized or has no terminal states defined.
func TerminalStateMap() map[string]bool {
	terminal := map[string]bool{}

	wf := wfconfig.GetWorkflow()
	if wf == nil {
		terminal["resolved"] = true
		terminal["closed"] = true
		return terminal
	}

	for _, state := range wf.States {
		if state.IsTerminal {
			name := strings.ToLower(strings.TrimSpace(state.Name))
			if name != "" {
				terminal[name] = true
			}
		}
	}

	if len(terminal) == 0 {
		terminal["resolved"] = true
		terminal["closed"] = true
	}

	return terminal
}

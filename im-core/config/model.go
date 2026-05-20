package config

type WorkflowConfig struct {
	Name                string            `yaml:"name"`
	InitialState        string            `yaml:"initial_state"`
	States              []State           `yaml:"states"`
	Transitions         []Transition      `yaml:"transitions"`
	TimingLabels        map[string]string `yaml:"timing_labels"`
	TicketStatusMapping map[string]string `yaml:"ticket_status_mapping"`
}

type State struct {
	Name       string `yaml:"name"`
	Label      string `yaml:"label"`
	IsTerminal bool   `yaml:"is_terminal,omitempty"`
}

type Transition struct {
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	TimingKey string `yaml:"timing_key,omitempty"`
	Rules     []Rule `yaml:"rules,omitempty"`
}

type Rule struct {
	Type string `yaml:"type"`
	Name string `yaml:"name,omitempty"` // only for plugin type
}

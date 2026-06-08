package config

type WorkflowConfig struct {
	Name                string            `yaml:"name" json:"name"`
	InitialState        string            `yaml:"initial_state" json:"initial_state"`
	States              []State           `yaml:"states" json:"states"`
	Transitions         []Transition      `yaml:"transitions" json:"transitions"`
	TimingLabels        map[string]string `yaml:"timing_labels" json:"timing_labels"`
	TicketStatusMapping map[string]string `yaml:"ticket_status_mapping" json:"ticket_status_mapping"`
}

type State struct {
	Name       string `yaml:"name" json:"name"`
	Label      string `yaml:"label" json:"label"`
	IsTerminal bool   `yaml:"is_terminal,omitempty" json:"is_terminal,omitempty"`
}

type Transition struct {
	From      string `yaml:"from" json:"from"`
	To        string `yaml:"to" json:"to"`
	TimingKey string `yaml:"timing_key,omitempty" json:"timing_key,omitempty"`
	Rules     []Rule `yaml:"rules,omitempty" json:"rules,omitempty"`
}

type Rule struct {
	Type string `yaml:"type" json:"type"`
	Name string `yaml:"name,omitempty" json:"name,omitempty"` // only for plugin type
}

type FormOptionEntry struct {
	Key   string `yaml:"key" json:"key"`
	Label string `yaml:"label" json:"label"`
}

type FormOptionsCategory struct {
	DisplayName string            `yaml:"display_name" json:"display_name"`
	Values      []FormOptionEntry `yaml:"values" json:"values"`
}

type FormOptionsConfig struct {
	Services     FormOptionsCategory `yaml:"services" json:"services"`
	Teams        FormOptionsCategory `yaml:"teams" json:"teams"`
	Severities   FormOptionsCategory `yaml:"severities" json:"severities"`
	Customers    FormOptionsCategory `yaml:"customers" json:"customers"`
	Environments FormOptionsCategory `yaml:"environments" json:"environments"`
	Regions      FormOptionsCategory `yaml:"regions" json:"regions"`
	Sources      FormOptionsCategory `yaml:"sources" json:"sources"`
	Causes       FormOptionsCategory `yaml:"causes" json:"causes"`
	Solutions    FormOptionsCategory `yaml:"solutions" json:"solutions"`
	Components   FormOptionsCategory `yaml:"components" json:"components"`
	Stakeholders FormOptionsCategory `yaml:"stakeholders" json:"stakeholders"`
}

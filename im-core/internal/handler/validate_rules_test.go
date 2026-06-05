package handler

import (
	"context"
	"testing"

	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/datatypes"
)

// mockGovernanceRule implements plugins.GovernanceRule for testing.
type mockGovernanceRule struct {
	name   string
	passed bool
	reason string
	err    error
}

func (m *mockGovernanceRule) Name() string { return m.name }
func (m *mockGovernanceRule) Check(_ context.Context, _ *models.Incident) (bool, string, error) {
	return m.passed, m.reason, m.err
}

// buildWorkflow builds a minimal WorkflowConfig for the resolved→closed transition
// with the given rules.
func buildWorkflow(rules []wfconfig.Rule) *wfconfig.WorkflowConfig {
	return &wfconfig.WorkflowConfig{
		Name:         "test",
		InitialState: "investigating",
		States: []wfconfig.State{
			{Name: "investigating"}, {Name: "resolved"}, {Name: "closed", IsTerminal: true},
		},
		Transitions: []wfconfig.Transition{
			{From: "investigating", To: "resolved"},
			{From: "resolved", To: "closed", Rules: rules},
		},
	}
}

// buildRegistry creates a PluginRegistry and registers the given rules.
func buildRegistry(rules ...plugins.GovernanceRule) *engine.PluginRegistry {
	r := engine.NewPluginRegistry()
	for _, rule := range rules {
		if err := r.RegisterGovernanceRule(rule); err != nil {
			panic(err)
		}
	}
	return r
}

func buildHandler(wf *wfconfig.WorkflowConfig, registry *engine.PluginRegistry) *IncidentHandler {
	return &IncidentHandler{
		wf:             wf,
		pluginRegistry: registry,
	}
}

func ptr[T any](v T) *T { return &v }

// ── validateRules tests ────────────────────────────────────────────────────────

func TestValidateRules_NoRules(t *testing.T) {
	h := buildHandler(buildWorkflow(nil), buildRegistry())
	err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed")
	if err != nil {
		t.Fatalf("expected no error with no rules, got: %v", err)
	}
}

func TestValidateRules_UnrelatedTransition(t *testing.T) {
	// Rules on resolved→closed should NOT fire for investigating→resolved.
	wf := buildWorkflow([]wfconfig.Rule{{Type: "plugin", Name: "block_rule"}})
	reg := buildRegistry(&mockGovernanceRule{name: "block_rule", passed: false, reason: "blocked"})
	h := buildHandler(wf, reg)

	err := h.validateRules(context.Background(), models.Incident{}, "investigating", "resolved")
	if err != nil {
		t.Fatalf("rules for a different transition should not fire, got: %v", err)
	}
}

func TestValidateRules_NilWorkflow(t *testing.T) {
	h := &IncidentHandler{wf: nil, pluginRegistry: buildRegistry()}
	err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed")
	if err == nil {
		t.Fatal("expected error with nil workflow")
	}
}

func TestValidateRules_RcaApproved_Blocks(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "rca_approved"}})
	h := buildHandler(wf, buildRegistry())
	inc := models.Incident{Metadata: datatypes.JSONMap{"rca_approved": false}}
	if err := h.validateRules(context.Background(), inc, "resolved", "closed"); err == nil {
		t.Fatal("expected RCA block")
	}
}

func TestValidateRules_RcaApproved_Passes(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "rca_approved"}})
	h := buildHandler(wf, buildRegistry())
	inc := models.Incident{Metadata: datatypes.JSONMap{"rca_approved": true}}
	if err := h.validateRules(context.Background(), inc, "resolved", "closed"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRules_StakeholderAssigned_Blocks(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "stakeholder_assigned"}})
	h := buildHandler(wf, buildRegistry())
	if err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed"); err == nil {
		t.Fatal("expected stakeholder block")
	}
}

func TestValidateRules_StakeholderAssigned_Passes(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "stakeholder_assigned"}})
	h := buildHandler(wf, buildRegistry())
	inc := models.Incident{CustomerID: ptr("cust-1")}
	if err := h.validateRules(context.Background(), inc, "resolved", "closed"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRules_Plugin_Passes(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "plugin", Name: "ok_rule"}})
	reg := buildRegistry(&mockGovernanceRule{name: "ok_rule", passed: true})
	h := buildHandler(wf, reg)
	if err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRules_Plugin_Blocks(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "plugin", Name: "block_rule"}})
	reg := buildRegistry(&mockGovernanceRule{name: "block_rule", passed: false, reason: "needs approval"})
	h := buildHandler(wf, reg)
	err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed")
	if err == nil {
		t.Fatal("expected block from plugin rule")
	}
	if err.Error() != "needs approval" {
		t.Fatalf("expected 'needs approval', got: %s", err.Error())
	}
}

func TestValidateRules_Plugin_EmptyReasonFallback(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "plugin", Name: "silent_rule"}})
	reg := buildRegistry(&mockGovernanceRule{name: "silent_rule", passed: false, reason: ""})
	h := buildHandler(wf, reg)
	err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed")
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "governance rule failed" {
		t.Fatalf("expected fallback message, got: %s", err.Error())
	}
}

func TestValidateRules_Plugin_NotRegistered(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "plugin", Name: "ghost_rule"}})
	h := buildHandler(wf, buildRegistry()) // ghost_rule not registered
	if err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed"); err == nil {
		t.Fatal("expected error for unregistered rule")
	}
}

func TestValidateRules_Plugin_EmptyName(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{{Type: "plugin", Name: ""}})
	h := buildHandler(wf, buildRegistry())
	if err := h.validateRules(context.Background(), models.Incident{}, "resolved", "closed"); err == nil {
		t.Fatal("expected error for empty plugin rule name")
	}
}

func TestValidateRules_MultipleRules_AllPass(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{
		{Type: "rca_approved"},
		{Type: "stakeholder_assigned"},
		{Type: "plugin", Name: "custom_rule"},
	})
	reg := buildRegistry(&mockGovernanceRule{name: "custom_rule", passed: true})
	h := buildHandler(wf, reg)
	inc := models.Incident{
		CustomerID: ptr("cust-1"),
		Metadata:   datatypes.JSONMap{"rca_approved": true},
	}
	if err := h.validateRules(context.Background(), inc, "resolved", "closed"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRules_MultipleRules_FirstFails(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{
		{Type: "rca_approved"},
		{Type: "plugin", Name: "ok_rule"},
	})
	reg := buildRegistry(&mockGovernanceRule{name: "ok_rule", passed: true})
	h := buildHandler(wf, reg)
	// rca_approved is false — should fail before reaching plugin
	inc := models.Incident{Metadata: datatypes.JSONMap{"rca_approved": false}}
	if err := h.validateRules(context.Background(), inc, "resolved", "closed"); err == nil {
		t.Fatal("expected rca_approved block")
	}
}

func TestValidateRules_MultipleRules_PluginFailsLast(t *testing.T) {
	wf := buildWorkflow([]wfconfig.Rule{
		{Type: "rca_approved"},
		{Type: "stakeholder_assigned"},
		{Type: "plugin", Name: "strict_rule"},
	})
	reg := buildRegistry(&mockGovernanceRule{name: "strict_rule", passed: false, reason: "strict block"})
	h := buildHandler(wf, reg)
	inc := models.Incident{
		CustomerID: ptr("cust-1"),
		Metadata:   datatypes.JSONMap{"rca_approved": true},
	}
	err := h.validateRules(context.Background(), inc, "resolved", "closed")
	if err == nil {
		t.Fatal("expected plugin block")
	}
	if err.Error() != "strict block" {
		t.Fatalf("expected 'strict block', got: %s", err.Error())
	}
}

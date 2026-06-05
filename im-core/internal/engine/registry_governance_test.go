package engine

import (
	"context"
	"sync"
	"testing"

	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
)

// mockRule implements plugins.GovernanceRule for testing.
type mockRule struct {
	name   string
	passed bool
	reason string
	err    error
}

func (m *mockRule) Name() string { return m.name }
func (m *mockRule) Check(_ context.Context, _ *models.Incident) (bool, string, error) {
	return m.passed, m.reason, m.err
}

func newRegistry() *PluginRegistry {
	return &PluginRegistry{
		bridgePlugins:   map[string]plugins.BridgePlugin{},
		governanceRules: map[string]plugins.GovernanceRule{},
	}
}

func TestRegistryGovernance_Register(t *testing.T) {
	r := newRegistry()
	rule := &mockRule{name: "my_rule", passed: true}

	if err := r.RegisterGovernanceRule(rule); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegistryGovernance_RegisterEmptyName(t *testing.T) {
	r := newRegistry()
	if err := r.RegisterGovernanceRule(&mockRule{name: ""}); err == nil {
		t.Fatal("expected error for empty rule name")
	}
}

func TestRegistryGovernance_RegisterDuplicate(t *testing.T) {
	r := newRegistry()
	rule := &mockRule{name: "dup_rule"}
	if err := r.RegisterGovernanceRule(rule); err != nil {
		t.Fatalf("first registration failed: %v", err)
	}
	if err := r.RegisterGovernanceRule(rule); err == nil {
		t.Fatal("expected error for duplicate registration")
	}
}

func TestRegistryGovernance_Get(t *testing.T) {
	r := newRegistry()
	rule := &mockRule{name: "get_rule", passed: true}
	_ = r.RegisterGovernanceRule(rule)

	got, err := r.GetGovernanceRule("get_rule")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name() != "get_rule" {
		t.Fatalf("expected get_rule, got %s", got.Name())
	}
}

func TestRegistryGovernance_GetNotFound(t *testing.T) {
	r := newRegistry()
	if _, err := r.GetGovernanceRule("missing"); err == nil {
		t.Fatal("expected error for missing rule")
	}
}

func TestRegistryGovernance_GetEmptyName(t *testing.T) {
	r := newRegistry()
	if _, err := r.GetGovernanceRule(""); err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestRegistryGovernance_Concurrent(t *testing.T) {
	r := newRegistry()
	var wg sync.WaitGroup

	// Register 10 distinct rules concurrently.
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			name := "rule_" + string(rune('a'+n))
			_ = r.RegisterGovernanceRule(&mockRule{name: name})
		}(i)
	}
	wg.Wait()

	// All should be retrievable without error.
	for i := 0; i < 10; i++ {
		name := "rule_" + string(rune('a'+i))
		if _, err := r.GetGovernanceRule(name); err != nil {
			t.Errorf("expected to find %s: %v", name, err)
		}
	}
}

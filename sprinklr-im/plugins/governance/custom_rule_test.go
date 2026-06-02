package governance

import (
	"context"
	"testing"

	"github.com/sprinklr/im-core/models"
)

func ptr[T any](v T) *T { return &v }

func TestCustomRule_Name(t *testing.T) {
	r := NewCustomRule()
	if r.Name() != "custom_rule" {
		t.Fatalf("expected custom_rule, got %s", r.Name())
	}
}

func TestCustomRule_NilIncident(t *testing.T) {
	r := NewCustomRule()
	passed, reason, err := r.Check(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if passed {
		t.Fatal("expected failed for nil incident")
	}
	if reason == "" {
		t.Fatal("expected non-empty reason")
	}
}

func TestCustomRule_NilMetadata(t *testing.T) {
	r := NewCustomRule()
	passed, reason, err := r.Check(context.Background(), &models.Incident{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if passed {
		t.Fatal("expected failed for nil metadata")
	}
	if reason == "" {
		t.Fatal("expected non-empty reason")
	}
}

func TestCustomRule_BypassFlag(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		Metadata: map[string]any{
			"custom_rule_passed": true,
		},
	}
	passed, reason, err := r.Check(context.Background(), inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !passed {
		t.Fatalf("expected pass with bypass flag, got reason: %s", reason)
	}
}

func TestCustomRule_AllChecksMissing(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		Metadata: map[string]any{},
	}
	passed, reason, err := r.Check(context.Background(), inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if passed {
		t.Fatal("expected failure when all checks missing")
	}
	for _, field := range []string{"rca_approved", "rca_doc_url", "pagerduty_resolved", "ticket_status_done", "bridge_closed_or_transcript", "stakeholder_assigned"} {
		if !contains(reason, field) {
			t.Errorf("expected %q in reason, got: %s", field, reason)
		}
	}
}

func TestCustomRule_AllChecksPassed(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		CustomerID: ptr("customer-123"),
		Metadata: map[string]any{
			"rca_approved": true,
			"rca_doc_url":  "https://docs.example.com/rca",
			"oncall_notify": map[string]any{
				"resolve_status": "sent",
			},
			"ticket_status":    "done",
			"bridge_closed":    true,
			"action_items_open": 0,
		},
	}
	passed, reason, err := r.Check(context.Background(), inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !passed {
		t.Fatalf("expected all checks to pass, got reason: %s", reason)
	}
	if reason != "" {
		t.Fatalf("expected empty reason, got: %s", reason)
	}
}

func TestCustomRule_StakeholderViaMetadata(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		// CustomerID is nil — stakeholder comes from metadata
		Metadata: map[string]any{
			"rca_approved": true,
			"rca_doc_url":  "https://docs.example.com/rca",
			"oncall_notify": map[string]any{
				"resolve_status": "sent",
			},
			"ticket_status":    "DONE", // case-insensitive
			"transcript_url":   "https://transcript.example.com",
			"action_items_open": 0,
			"stakeholder":       "oncall-team",
		},
	}
	passed, reason, err := r.Check(context.Background(), inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !passed {
		t.Fatalf("expected pass with metadata stakeholder, got: %s", reason)
	}
}

func TestCustomRule_PartialFailures(t *testing.T) {
	tests := []struct {
		name        string
		metadata    map[string]any
		customerID  *string
		wantMissing string
	}{
		{
			name: "rca not approved",
			metadata: map[string]any{
				"rca_doc_url":      "https://docs.example.com/rca",
				"oncall_notify":    map[string]any{"resolve_status": "sent"},
				"ticket_status":    "done",
				"bridge_closed":    true,
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "rca_approved",
		},
		{
			name: "rca doc url missing",
			metadata: map[string]any{
				"rca_approved":     true,
				"oncall_notify":    map[string]any{"resolve_status": "sent"},
				"ticket_status":    "done",
				"bridge_closed":    true,
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "rca_doc_url",
		},
		{
			name: "pagerduty not resolved",
			metadata: map[string]any{
				"rca_approved":     true,
				"rca_doc_url":      "https://docs.example.com/rca",
				"oncall_notify":    map[string]any{"resolve_status": "pending"},
				"ticket_status":    "done",
				"bridge_closed":    true,
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "pagerduty_resolved",
		},
		{
			name: "ticket not done",
			metadata: map[string]any{
				"rca_approved":     true,
				"rca_doc_url":      "https://docs.example.com/rca",
				"oncall_notify":    map[string]any{"resolve_status": "sent"},
				"ticket_status":    "in_progress",
				"bridge_closed":    true,
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "ticket_status_done",
		},
		{
			name: "open action items",
			metadata: map[string]any{
				"rca_approved":     true,
				"rca_doc_url":      "https://docs.example.com/rca",
				"oncall_notify":    map[string]any{"resolve_status": "sent"},
				"ticket_status":    "done",
				"bridge_closed":    true,
				"action_items_open": 3,
				"stakeholder":       "team",
			},
			wantMissing: "action_items_open",
		},
		{
			name: "no bridge and no transcript",
			metadata: map[string]any{
				"rca_approved":     true,
				"rca_doc_url":      "https://docs.example.com/rca",
				"oncall_notify":    map[string]any{"resolve_status": "sent"},
				"ticket_status":    "done",
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "bridge_closed_or_transcript",
		},
		{
			name: "no stakeholder",
			metadata: map[string]any{
				"rca_approved":     true,
				"rca_doc_url":      "https://docs.example.com/rca",
				"oncall_notify":    map[string]any{"resolve_status": "sent"},
				"ticket_status":    "done",
				"bridge_closed":    true,
				"action_items_open": 0,
			},
			wantMissing: "stakeholder_assigned",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := NewCustomRule()
			inc := &models.Incident{
				CustomerID: tc.customerID,
				Metadata:   tc.metadata,
			}
			passed, reason, err := r.Check(context.Background(), inc)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if passed {
				t.Fatal("expected failure")
			}
			if !contains(reason, tc.wantMissing) {
				t.Errorf("expected %q in reason, got: %s", tc.wantMissing, reason)
			}
		})
	}
}

func TestCustomRule_ActionItemsFloat64(t *testing.T) {
	// JSON unmarshalling produces float64 for numbers — test that path too.
	r := NewCustomRule()
	inc := &models.Incident{
		CustomerID: ptr("c-1"),
		Metadata: map[string]any{
			"rca_approved":     true,
			"rca_doc_url":      "https://docs.example.com/rca",
			"oncall_notify":    map[string]any{"resolve_status": "sent"},
			"ticket_status":    "done",
			"bridge_closed":    true,
			"action_items_open": float64(0),
		},
	}
	passed, reason, err := r.Check(context.Background(), inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !passed {
		t.Fatalf("expected pass with float64(0) action items, got: %s", reason)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}

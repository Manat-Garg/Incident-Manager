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

// When neither RCA approval nor a stakeholder is present, both checks fail.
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
	for _, field := range []string{"rca_approved", "stakeholder_assigned"} {
		if !contains(reason, field) {
			t.Errorf("expected %q in reason, got: %s", field, reason)
		}
	}
}

// RCA approved via the first-class RCA entity + stakeholder via CustomerID.
func TestCustomRule_AllChecksPassed_RCAEntity(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		CustomerID: ptr("customer-123"),
		RCA:        &models.RCA{Status: string(models.RCAStatusApproved)},
		Metadata:   map[string]any{},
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

// Backward-compatible path: RCA not preloaded, approval read from metadata flag.
func TestCustomRule_RCAApprovedViaMetadataFallback(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		CustomerID: ptr("customer-123"),
		Metadata: map[string]any{
			"rca_approved": true,
		},
	}
	passed, reason, err := r.Check(context.Background(), inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !passed {
		t.Fatalf("expected pass with metadata rca_approved, got: %s", reason)
	}
}

// Stakeholder satisfied via metadata rather than CustomerID.
func TestCustomRule_StakeholderViaMetadata(t *testing.T) {
	r := NewCustomRule()
	inc := &models.Incident{
		// CustomerID is nil — stakeholder comes from metadata
		RCA:      &models.RCA{Status: string(models.RCAStatusApproved)},
		Metadata: map[string]any{"stakeholder": "oncall-team"},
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
	approvedRCA := &models.RCA{Status: string(models.RCAStatusApproved)}

	tests := []struct {
		name        string
		metadata    map[string]any
		customerID  *string
		rca         *models.RCA
		wantMissing string
	}{
		{
			name:        "rca not approved",
			customerID:  ptr("customer-1"),
			metadata:    map[string]any{},
			wantMissing: "rca_approved",
		},
		{
			name:        "rca present but draft",
			customerID:  ptr("customer-1"),
			rca:         &models.RCA{Status: string(models.RCAStatusDraft)},
			metadata:    map[string]any{},
			wantMissing: "rca_approved",
		},
		{
			name:        "no stakeholder",
			rca:         approvedRCA,
			metadata:    map[string]any{},
			wantMissing: "stakeholder_assigned",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := NewCustomRule()
			inc := &models.Incident{
				CustomerID: tc.customerID,
				RCA:        tc.rca,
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

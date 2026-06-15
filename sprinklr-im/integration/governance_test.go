package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"
	core "github.com/sprinklr/im-core/api"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/sprinklr-im/plugins/governance"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupServer(t *testing.T) (http.Handler, *gorm.DB) {
	t.Helper()

	// Tests run from sprinklr-im/integration/ — root is two levels up.
	root := "../../"
	_ = godotenv.Load(root + ".env.local")
	_ = godotenv.Load(root + ".env")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"), os.Getenv("DB_PORT"), os.Getenv("DB_SSLMODE"),
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}

	wfPath := root + "sprinklr-im/config/sprinklr_workflow.yaml"
	foPath := root + "sprinklr-im/config/form_options.yaml"

	server := core.NewServer(db, wfPath, foPath)

	// Stub auth: injects a test user with all permissions — no real JWT needed.
	server.SetAuthMiddleware(core.NewAuthMiddleware(func(_ string) (*core.Claims, error) {
		return &core.Claims{
			OID:    "test-oid",
			Email:  "test@example.com",
			Groups: []string{"test-group"},
		}, nil
	}))

	server.SetGroupPermissions(map[string][]string{
		"test-group": {
			"incident.create", "incident.read", "incident.update",
			"incident.list", "incident.transition", "incident.close", "bridge.manage",
		},
	})

	if err := server.RegisterGovernanceRule(governance.NewCustomRule()); err != nil {
		t.Fatalf("register governance rule: %v", err)
	}

	h, err := server.BuildHandler()
	if err != nil {
		t.Fatalf("build handler: %v", err)
	}

	return h, db
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func parseBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("parse response body: %v\nbody: %s", err, w.Body.String())
	}
	return m
}

// TestGovernanceRule_EndToEnd walks an incident from investigating → resolved,
// verifies the custom_rule blocks closure, then satisfies all checks and closes.
func TestGovernanceRule_EndToEnd(t *testing.T) {
	h, db := setupServer(t)

	// ── 1. Create incident ───────────────────────────────────────────────────
	w := doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
		"title":    "governance-e2e-test",
		"severity": "P2",
		"service":  "payments",
		"customer": map[string]any{"customer_id": "test-customer"},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d — %s", w.Code, w.Body)
	}
	incidentID := parseBody(t, w)["id"].(string)
	t.Logf("created incident %s", incidentID)

	t.Cleanup(func() {
		db.Exec("DELETE FROM timeline_entries WHERE incident_id = ?", incidentID)
		db.Exec("DELETE FROM rcas WHERE incident_id = ?", incidentID)
		db.Exec("DELETE FROM incidents WHERE id = ?", incidentID)
	})

	// ── 2. Walk to resolved ──────────────────────────────────────────────────
	for _, state := range []string{"mitigating", "monitoring", "resolved"} {
		w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": state})
		if w.Code != http.StatusOK {
			t.Fatalf("transition to %s: expected 200, got %d — %s", state, w.Code, w.Body)
		}
		t.Logf("transitioned to %s", state)
	}

	// ── 3. Attempt close — plugin should block with missing field list ───────
	w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": "closed"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected governance block (400), got %d — %s", w.Code, w.Body)
	}
	errMsg := parseBody(t, w)["error"].(string)
	t.Logf("governance blocked as expected: %s", errMsg)
	if !containsStr(errMsg, "missing:") {
		t.Errorf("expected plugin 'missing:' message, got: %s", errMsg)
	}

	// ── 4. Create and approve RCA via the RCA API ─────────────────────────────
	w = doJSON(t, h, http.MethodPatch, "/api/incidents/"+incidentID+"/rca", map[string]any{
		"content": map[string]any{
			"summary":     "Test RCA summary",
			"description": "Test RCA description",
		},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("patch RCA: expected 200, got %d — %s", w.Code, w.Body)
	}
	t.Logf("RCA created")

	w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/rca/approve", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("approve RCA: expected 200, got %d — %s", w.Code, w.Body)
	}
	t.Logf("RCA approved")

	// ── 5. Patch all required metadata fields (except rca_approved, now handled by RCA table) ───
	w = doJSON(t, h, http.MethodPatch, "/api/incidents/"+incidentID, map[string]any{
		"metadata": map[string]any{
			"rca_doc_url":       "https://docs.example.com/rca/e2e",
			"oncall_notify":     map[string]any{"resolve_status": "sent"},
			"ticket_status":     "done",
			"bridge_closed":     true,
			"action_items_open": 0,
			"stakeholder":       "oncall-team",
		},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("patch metadata: expected 200, got %d — %s", w.Code, w.Body)
	}
	t.Logf("metadata patched")

	// ── 6. Closure should now succeed ────────────────────────────────────────
	w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": "closed"})
	if w.Code != http.StatusOK {
		t.Fatalf("close: expected 200, got %d — %s", w.Code, w.Body)
	}
	t.Logf("incident closed — governance rule passed")

	var inc models.Incident
	if err := db.First(&inc, "id = ?", incidentID).Error; err != nil {
		t.Fatalf("fetch incident: %v", err)
	}
	if inc.CurrentState != "closed" {
		t.Fatalf("expected state=closed, got %s", inc.CurrentState)
	}
}

// TestGovernanceRule_PartialMetadata verifies each missing field is reported correctly.
func TestGovernanceRule_PartialMetadata(t *testing.T) {
	h, db := setupServer(t)

	w := doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
		"title":    "governance-partial-test",
		"severity": "P3",
		"service":  "auth",
		"customer": map[string]any{"customer_id": "test-customer"},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d — %s", w.Code, w.Body)
	}
	incidentID := parseBody(t, w)["id"].(string)
	t.Cleanup(func() {
		db.Exec("DELETE FROM timeline_entries WHERE incident_id = ?", incidentID)
		db.Exec("DELETE FROM rcas WHERE incident_id = ?", incidentID)
		db.Exec("DELETE FROM incidents WHERE id = ?", incidentID)
	})

	for _, state := range []string{"mitigating", "monitoring", "resolved"} {
		w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": state})
		if w.Code != http.StatusOK {
			t.Fatalf("transition to %s: %d — %s", state, w.Code, w.Body)
		}
	}

	tests := []struct {
		name        string
		metadata    map[string]any
		wantMissing string
	}{
		{
			name: "rca approved but no doc",
			metadata: map[string]any{
				"oncall_notify":     map[string]any{"resolve_status": "sent"},
				"ticket_status":     "done",
				"bridge_closed":     true,
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "rca_doc_url",
		},
		{
			name: "rca approved + doc but no pagerduty",
			metadata: map[string]any{
				"rca_doc_url":       "https://docs.example.com/rca",
				"ticket_status":     "done",
				"bridge_closed":     true,
				"action_items_open": 0,
				"stakeholder":       "team",
			},
			wantMissing: "pagerduty_resolved",
		},
		{
			name: "all except action_items_open",
			metadata: map[string]any{
				"rca_doc_url":       "https://docs.example.com/rca",
				"oncall_notify":     map[string]any{"resolve_status": "sent"},
				"ticket_status":     "done",
				"bridge_closed":     true,
				// action_items_open intentionally omitted
				"stakeholder":       "team",
			},
			wantMissing: "action_items_open",
		},
	}

	// Create and approve RCA once for all partial tests
	w = doJSON(t, h, http.MethodPatch, "/api/incidents/"+incidentID+"/rca", map[string]any{
		"content": map[string]any{
			"summary":     "Test RCA summary",
			"description": "Test RCA description",
		},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("patch RCA: expected 200, got %d — %s", w.Code, w.Body)
	}
	w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/rca/approve", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("approve RCA: expected 200, got %d — %s", w.Code, w.Body)
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w = doJSON(t, h, http.MethodPatch, "/api/incidents/"+incidentID, map[string]any{
				"metadata": tc.metadata,
			})
			if w.Code != http.StatusOK {
				t.Fatalf("patch: %d — %s", w.Code, w.Body)
			}

			w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": "closed"})
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected block (400), got %d — %s", w.Code, w.Body)
			}
			errMsg := parseBody(t, w)["error"].(string)
			if !containsStr(errMsg, tc.wantMissing) {
				t.Errorf("expected %q in error, got: %s", tc.wantMissing, errMsg)
			}
			t.Logf("blocked correctly: %s", errMsg)
		})
	}
}

func containsStr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && func() bool {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	}())
}

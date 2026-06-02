package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/internal/authz"
	"github.com/sprinklr/im-core/internal/database"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/handler"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/sprinklr-im/plugins/governance"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// stubAuthMiddleware injects fake user_groups so RBAC passes without a real token.
func stubAuthMiddleware(groups []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_oid", "test-oid")
		c.Set("user_email", "test@example.com")
		c.Set("user_groups", groups)
		c.Next()
	}
}

func setupTestServer(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()

	// Load env from project root (tests run from im-core/internal/handler/).
	root := "../../../"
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

	// Migrate models.
	database.RegisterModels(
		&models.Incident{}, &models.Ticket{}, &models.ActionItem{},
		&models.TimelineEntry{}, &models.Bridge{}, &models.IntegrationJob{},
		&models.AuditLog{}, &models.Attachment{},
	)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Load workflow config.
	wfPath := root + "sprinklr-im/config/sprinklr_workflow.yaml"
	if err := wfconfig.InitWorkflow(wfPath); err != nil {
		t.Fatalf("workflow init: %v", err)
	}

	// Build registry with the real CustomRule.
	reg := engine.NewPluginRegistry()
	if err := reg.RegisterGovernanceRule(governance.NewCustomRule()); err != nil {
		t.Fatalf("register governance rule: %v", err)
	}

	// All permissions for the test group.
	authz.SetGroupPermissions(map[string][]string{
		"test-group": {
			"incident.create", "incident.read", "incident.update",
			"incident.list", "incident.transition", "incident.close", "bridge.manage",
		},
	})

	gin.SetMode(gin.TestMode)
	router := handler.SetupRouter(db, reg, stubAuthMiddleware([]string{"test-group"}))
	return router, db
}

func doJSON(t *testing.T, router *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func parseBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("parse response: %v\nbody: %s", err, w.Body.String())
	}
	return m
}

// TestGovernanceRule_EndToEnd walks an incident from investigating → resolved,
// then verifies the custom_rule blocks closure, and finally patches all required
// metadata fields and confirms closure succeeds.
func TestGovernanceRule_EndToEnd(t *testing.T) {
	router, db := setupTestServer(t)

	// ── 1. Create incident ───────────────────────────────────────────────────
	// customer_id satisfies the built-in stakeholder_assigned rule so the
	// plugin rule gets a chance to run and report its own missing fields.
	// rca_approved:true in metadata satisfies the built-in rca_approved rule.
	w := doJSON(t, router, http.MethodPost, "/api/incident", map[string]any{
		"title":    "governance-e2e-test",
		"severity": "P2",
		"service":  "payments",
		"customer": map[string]any{
			"customer_id": "test-customer",
		},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
		"metadata": map[string]any{
			"rca_approved": true,
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d — %s", w.Code, w.Body)
	}
	body := parseBody(t, w)
	incidentID := body["id"].(string)
	t.Logf("created incident %s", incidentID)

	t.Cleanup(func() {
		db.Exec("DELETE FROM timeline_entries WHERE incident_id = ?", incidentID)
		db.Exec("DELETE FROM incidents WHERE id = ?", incidentID)
	})

	// ── 2. Walk to resolved ──────────────────────────────────────────────────
	for _, state := range []string{"mitigating", "monitoring", "resolved"} {
		w = doJSON(t, router, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": state})
		if w.Code != http.StatusOK {
			t.Fatalf("transition to %s: expected 200, got %d — %s", state, w.Code, w.Body)
		}
		t.Logf("transitioned to %s", state)
	}

	// ── 3. Attempt close — plugin should block with detailed missing list ────
	// Built-in rules pass (rca_approved=true in metadata, customer_id set).
	// Plugin runs and lists all remaining missing fields.
	w = doJSON(t, router, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": "closed"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected governance block (400), got %d — %s", w.Code, w.Body)
	}
	errMsg := parseBody(t, w)["error"].(string)
	t.Logf("governance blocked as expected: %s", errMsg)
	if !contains(errMsg, "missing:") {
		t.Errorf("expected plugin 'missing:' block message, got: %s", errMsg)
	}

	// ── 4. Patch metadata to satisfy all governance checks ──────────────────
	w = doJSON(t, router, http.MethodPatch, "/api/incidents/"+incidentID, map[string]any{
		"metadata": map[string]any{
			"rca_approved": true,
			"rca_doc_url":  "https://docs.example.com/rca/governance-e2e",
			"oncall_notify": map[string]any{
				"resolve_status": "sent",
			},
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

	// ── 5. Now closure should succeed ────────────────────────────────────────
	w = doJSON(t, router, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": "closed"})
	if w.Code != http.StatusOK {
		t.Fatalf("close: expected 200, got %d — %s", w.Code, w.Body)
	}
	t.Logf("incident closed successfully — governance rule passed")

	// Verify state in DB.
	var inc models.Incident
	if err := db.First(&inc, "id = ?", incidentID).Error; err != nil {
		t.Fatalf("fetch incident: %v", err)
	}
	if inc.CurrentState != "closed" {
		t.Fatalf("expected state=closed, got %s", inc.CurrentState)
	}
}

// TestGovernanceRule_PartialMetadata verifies specific missing fields are reported.
func TestGovernanceRule_PartialMetadata(t *testing.T) {
	router, db := setupTestServer(t)

	// customer_id is set so the built-in stakeholder_assigned rule passes,
	// letting the plugin rule run and report its own missing fields.
	w := doJSON(t, router, http.MethodPost, "/api/incident", map[string]any{
		"title":    "governance-partial-test",
		"severity": "P3",
		"service":  "auth",
		"customer": map[string]any{
			"customer_id": "test-customer",
		},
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
		db.Exec("DELETE FROM incidents WHERE id = ?", incidentID)
	})

	for _, state := range []string{"mitigating", "monitoring", "resolved"} {
		w = doJSON(t, router, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": state})
		if w.Code != http.StatusOK {
			t.Fatalf("transition to %s: %d — %s", state, w.Code, w.Body)
		}
	}

	tests := []struct {
		name        string
		metadata    map[string]any
		wantBlocked bool
		wantMissing string
	}{
		{
			name:        "only rca_approved set",
			metadata:    map[string]any{"rca_approved": true},
			wantBlocked: true,
			wantMissing: "rca_doc_url",
		},
		{
			name: "rca + doc but no pagerduty",
			metadata: map[string]any{
				"rca_approved": true,
				"rca_doc_url":  "https://docs.example.com/rca",
			},
			wantBlocked: true,
			wantMissing: "pagerduty_resolved",
		},
		{
			name: "all except action_items_open",
			metadata: map[string]any{
				"rca_approved":  true,
				"rca_doc_url":   "https://docs.example.com/rca",
				"oncall_notify": map[string]any{"resolve_status": "sent"},
				"ticket_status": "done",
				"bridge_closed": true,
				// action_items_open intentionally omitted — plugin returns -1 for missing int
			},
			wantBlocked: true,
			wantMissing: "action_items_open",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w = doJSON(t, router, http.MethodPatch, "/api/incidents/"+incidentID, map[string]any{
				"metadata": tc.metadata,
			})
			if w.Code != http.StatusOK {
				t.Fatalf("patch: %d — %s", w.Code, w.Body)
			}

			w = doJSON(t, router, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": "closed"})
			if tc.wantBlocked {
				if w.Code != http.StatusBadRequest {
					t.Fatalf("expected block, got %d — %s", w.Code, w.Body)
				}
				errMsg := parseBody(t, w)["error"].(string)
				if !contains(errMsg, tc.wantMissing) {
					t.Errorf("expected %q in error, got: %s", tc.wantMissing, errMsg)
				}
				t.Logf("blocked correctly: %s", errMsg)
			}
		})
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && func() bool {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	}())
}

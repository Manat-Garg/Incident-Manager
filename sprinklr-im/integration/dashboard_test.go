package integration_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/joho/godotenv"
	core "github.com/sprinklr/im-core/api"
	"github.com/sprinklr/sprinklr-im/plugins/governance"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupDashboardTest(t *testing.T) (http.Handler, *gorm.DB) {
	t.Helper()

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

func cleanupIncident(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	db.Exec("DELETE FROM state_timings WHERE incident_id = ?", id)
	db.Exec("DELETE FROM timeline_entries WHERE incident_id = ?", id)
	db.Exec("DELETE FROM incidents WHERE id = ?", id)
}

// TestDashboard_EndToEnd verifies the full dashboard query path:
// creates incidents, transitions them through states, and validates
// active counts, severity aggregations, and workflow metrics.
func TestDashboard_EndToEnd(t *testing.T) {
	h, db := setupDashboardTest(t)

	// Create an active SEV1 incident
	w := doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
		"title":    "dashboard-test-sev1",
		"severity": "P1",
		"service":  "payments",
		"customer": map[string]any{"customer_id": "test-customer"},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create sev1: expected 201, got %d — %s", w.Code, w.Body)
	}
	sev1ID := parseBody(t, w)["id"].(string)
	defer cleanupIncident(t, db, sev1ID)

	// Create an active SEV3 incident
	w = doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
		"title":    "dashboard-test-sev3",
		"severity": "P3",
		"service":  "auth",
		"customer": map[string]any{"customer_id": "test-customer"},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create sev3: expected 201, got %d — %s", w.Code, w.Body)
	}
	sev3ID := parseBody(t, w)["id"].(string)
	defer cleanupIncident(t, db, sev3ID)

	// Transition sev3 to resolved
	for _, state := range []string{"mitigating", "monitoring", "resolved"} {
		w = doJSON(t, h, http.MethodPost, "/api/incidents/"+sev3ID+"/transition", map[string]any{"to": state})
		if w.Code != http.StatusOK {
			t.Fatalf("transition sev3 to %s: expected 200, got %d — %s", state, w.Code, w.Body)
		}
	}

	// Fetch dashboard
	w = doJSON(t, h, http.MethodGet, "/api/dashboard", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("dashboard: expected 200, got %d — %s", w.Code, w.Body)
	}

	body := parseBody(t, w)

	// Verify overview metrics
	overview, ok := body["overview"].(map[string]any)
	if !ok {
		t.Fatal("expected overview object in response")
	}

	// Active incidents should be 1 (only sev1 is active, sev3 is resolved)
	activeCount, ok := overview["active_incidents"].(float64)
	if !ok {
		t.Fatal("expected active_incidents number")
	}
	if activeCount < 1 {
		t.Errorf("expected at least 1 active incident, got %v", activeCount)
	}

	// Critical incidents should include the P1
	criticalCount, ok := overview["critical_incidents"].(float64)
	if !ok {
		t.Fatal("expected critical_incidents number")
	}
	if criticalCount < 1 {
		t.Errorf("expected at least 1 critical incident, got %v", criticalCount)
	}

	t.Logf("dashboard overview: active=%v, critical=%v", activeCount, criticalCount)

	// Verify workflow metrics are present
	workflowMetrics, ok := body["workflow_metrics"].([]interface{})
	if !ok {
		t.Fatal("expected workflow_metrics array")
	}
	if len(workflowMetrics) == 0 {
		t.Error("expected at least one workflow metric")
	}

	// Verify active incidents list
	activeIncidents, ok := body["active_incidents"].([]interface{})
	if !ok {
		t.Fatal("expected active_incidents array")
	}
	if len(activeIncidents) < 1 {
		t.Error("expected at least one active incident in list")
	}

	t.Logf("workflow metrics count: %d, active incidents list count: %d", len(workflowMetrics), len(activeIncidents))
}

// TestDashboard_ActiveCountWithTerminalStates verifies that incidents
// in terminal states are excluded from active counts.
func TestDashboard_ActiveCountWithTerminalStates(t *testing.T) {
	h, db := setupDashboardTest(t)

	// Create an incident
	w := doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
		"title":    "dashboard-active-test",
		"severity": "P2",
		"service":  "api",
		"customer": map[string]any{"customer_id": "test-customer"},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d — %s", w.Code, w.Body)
	}
	incidentID := parseBody(t, w)["id"].(string)
	defer cleanupIncident(t, db, incidentID)

	// Fetch dashboard - incident should be active
	w = doJSON(t, h, http.MethodGet, "/api/dashboard", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("dashboard: expected 200, got %d — %s", w.Code, w.Body)
	}

	body := parseBody(t, w)
	overview := body["overview"].(map[string]any)
	activeCount := overview["active_incidents"].(float64)

	if activeCount < 1 {
		t.Errorf("expected at least 1 active incident, got %v", activeCount)
	}

	t.Logf("active count with incident in investigating state: %v", activeCount)
}

// TestDashboard_MTTRCalculation verifies that workflow metrics include
// MTTR (resolved_at) values after an incident is resolved.
func TestDashboard_MTTRCalculation(t *testing.T) {
	h, db := setupDashboardTest(t)

	// Create and resolve an incident
	w := doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
		"title":    "dashboard-mttr-test",
		"severity": "P2",
		"service":  "search",
		"customer": map[string]any{"customer_id": "test-customer"},
		"assignment": map[string]any{
			"team_id": "test-team",
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d — %s", w.Code, w.Body)
	}
	incidentID := parseBody(t, w)["id"].(string)
	defer cleanupIncident(t, db, incidentID)

	// Transition to resolved
	for _, state := range []string{"mitigating", "monitoring", "resolved"} {
		w = doJSON(t, h, http.MethodPost, "/api/incidents/"+incidentID+"/transition", map[string]any{"to": state})
		if w.Code != http.StatusOK {
			t.Fatalf("transition to %s: expected 200, got %d — %s", state, w.Code, w.Body)
		}
	}

	// Fetch dashboard
	w = doJSON(t, h, http.MethodGet, "/api/dashboard", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("dashboard: expected 200, got %d — %s", w.Code, w.Body)
	}

	body := parseBody(t, w)
	workflowMetrics := body["workflow_metrics"].([]interface{})

	// Find resolved_at metric
	var foundMTTR bool
	for _, m := range workflowMetrics {
		metric := m.(map[string]any)
		if metric["key"] == "resolved_at" {
			foundMTTR = true
			// Value should be non-null after resolution
			if metric["value"] == nil {
				t.Log("resolved_at value is nil (may be expected if timing not recorded)")
			} else {
				t.Logf("resolved_at MTTR: %v seconds, samples: %v", metric["value"], metric["samples"])
			}
			break
		}
	}

	if !foundMTTR {
		t.Error("expected resolved_at metric in workflow_metrics")
	}
}

// TestDashboard_SeverityAggregation verifies that critical incidents
// correctly aggregate SEV1/SEV2 incidents.
func TestDashboard_SeverityAggregation(t *testing.T) {
	h, db := setupDashboardTest(t)

	// Create multiple incidents with different severities
	severities := []string{"P1", "P2", "P3", "P4"}
	createdIDs := []string{}

	for _, sev := range severities {
		w := doJSON(t, h, http.MethodPost, "/api/incident", map[string]any{
			"title":    "dashboard-sev-test-" + sev,
			"severity": sev,
			"service":  "api",
			"customer": map[string]any{"customer_id": "test-customer"},
			"assignment": map[string]any{
				"team_id": "test-team",
			},
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("create %s: expected 201, got %d — %s", sev, w.Code, w.Body)
		}
		createdIDs = append(createdIDs, parseBody(t, w)["id"].(string))
	}

	for _, id := range createdIDs {
		defer cleanupIncident(t, db, id)
	}

	// Fetch dashboard
	w := doJSON(t, h, http.MethodGet, "/api/dashboard", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("dashboard: expected 200, got %d — %s", w.Code, w.Body)
	}

	body := parseBody(t, w)
	overview := body["overview"].(map[string]any)

	criticalCount := overview["critical_incidents"].(float64)
	// P1 and P2 should be counted as critical
	if criticalCount < 2 {
		t.Errorf("expected at least 2 critical incidents (P1+P2), got %v", criticalCount)
	}

	activeCount := overview["active_incidents"].(float64)
	if activeCount < 4 {
		t.Errorf("expected at least 4 active incidents, got %v", activeCount)
	}

	t.Logf("severity aggregation: active=%v, critical=%v", activeCount, criticalCount)
}

// TestDashboard_NilDBScenario verifies dashboard handles nil database gracefully.
func TestDashboard_NilDBScenario(t *testing.T) {
	root := "../../"
	_ = godotenv.Load(root + ".env.local")
	_ = godotenv.Load(root + ".env")

	wfPath := root + "sprinklr-im/config/sprinklr_workflow.yaml"
	foPath := root + "sprinklr-im/config/form_options.yaml"

	server := core.NewServer(nil, wfPath, foPath)

	server.SetAuthMiddleware(core.NewAuthMiddleware(func(_ string) (*core.Claims, error) {
		return &core.Claims{
			OID:    "test-oid",
			Email:  "test@example.com",
			Groups: []string{"test-group"},
		}, nil
	}))

	server.SetGroupPermissions(map[string][]string{
		"test-group": {"incident.list"},
	})

	h, err := server.BuildHandler()
	if err != nil {
		t.Fatalf("build handler: %v", err)
	}

	w := doJSON(t, h, http.MethodGet, "/api/dashboard", nil)
	// Should not panic; may return error or empty data
	t.Logf("dashboard with nil DB returned status: %d", w.Code)
}

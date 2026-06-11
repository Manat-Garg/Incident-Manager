package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/gin-gonic/gin"
)

func setupFormOptionsTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/form-options", getFormOptions)
	router.GET("/api/form-options/:category", getFormOptionCategory)
	return router
}

func loadTestFormOptions() {
	testCfg := &wfconfig.FormOptionsConfig{
		Services: wfconfig.FormOptionsCategory{
			DisplayName: "Service",
			Values: []wfconfig.FormOptionEntry{
				{Key: "dashboard", Label: "Dashboard"},
				{Key: "api", Label: "Public API"},
			},
		},
		Teams: wfconfig.FormOptionsCategory{
			DisplayName: "Team",
			Values: []wfconfig.FormOptionEntry{
				{Key: "platform_ops", Label: "Platform Ops"},
			},
		},
		Severities: wfconfig.FormOptionsCategory{
			DisplayName: "Severity",
			Values: []wfconfig.FormOptionEntry{
				{Key: "SEV1", Label: "SEV1 - Critical"},
				{Key: "SEV2", Label: "SEV2 - High"},
			},
		},
		Customers: wfconfig.FormOptionsCategory{
			DisplayName: "Customer",
			Values: []wfconfig.FormOptionEntry{
				{Key: "acme", Label: "Acme Corp"},
			},
		},
		Environments: wfconfig.FormOptionsCategory{
			DisplayName: "Environment",
			Values: []wfconfig.FormOptionEntry{
				{Key: "prod", Label: "prod"},
			},
		},
		Regions: wfconfig.FormOptionsCategory{
			DisplayName: "Region",
			Values: []wfconfig.FormOptionEntry{
				{Key: "us", Label: "US"},
			},
		},
		Sources: wfconfig.FormOptionsCategory{
			DisplayName: "Source of Request",
			Values: []wfconfig.FormOptionEntry{
				{Key: "monitoring", Label: "MONITORING"},
			},
		},
		Causes: wfconfig.FormOptionsCategory{
			DisplayName: "Cause",
			Values: []wfconfig.FormOptionEntry{
				{Key: "dev_issue", Label: "Dev Issue"},
			},
		},
		Solutions: wfconfig.FormOptionsCategory{
			DisplayName: "Functional Solution",
			Values: []wfconfig.FormOptionEntry{
				{Key: "platform", Label: "Platform"},
			},
		},
		Components: wfconfig.FormOptionsCategory{
			DisplayName: "Component",
			Values: []wfconfig.FormOptionEntry{
				{Key: "api", Label: "API"},
			},
		},
		Stakeholders: wfconfig.FormOptionsCategory{
			DisplayName: "Stakeholder",
			Values: []wfconfig.FormOptionEntry{
				{Key: "sre_oncall", Label: "SRE On-Call"},
			},
		},
	}

	wfconfig.FormOptions = testCfg
}

func resetFormOptions() {
	wfconfig.FormOptions = nil
}

func TestGetFormOptions_ReturnsAllCategories(t *testing.T) {
	loadTestFormOptions()
	defer resetFormOptions()

	router := setupFormOptionsTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/form-options", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	expectedCategories := []string{
		"services", "teams", "severities", "customers",
		"environments", "regions", "sources", "causes",
		"solutions", "components", "stakeholders",
	}

	for _, cat := range expectedCategories {
		if _, ok := resp[cat]; !ok {
			t.Errorf("expected category %q in response, not found", cat)
		}
	}
}

func TestGetFormOptions_NilConfig_Returns500(t *testing.T) {
	resetFormOptions()

	router := setupFormOptionsTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/form-options", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["error"] != "form options config not loaded" {
		t.Fatalf("unexpected error message: %s", resp["error"])
	}
}

func TestGetFormOptionCategory_Services_Returns200(t *testing.T) {
	loadTestFormOptions()
	defer resetFormOptions()

	router := setupFormOptionsTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/form-options/services", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string][]wfconfig.FormOptionEntry
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	values, ok := resp["services"]
	if !ok {
		t.Fatal("expected 'services' key in response")
	}

	if len(values) != 2 {
		t.Fatalf("expected 2 service entries, got %d", len(values))
	}

	if values[0].Key != "dashboard" || values[0].Label != "Dashboard" {
		t.Errorf("unexpected first entry: %+v", values[0])
	}
}

func TestGetFormOptionCategory_Teams_Returns200(t *testing.T) {
	loadTestFormOptions()
	defer resetFormOptions()

	router := setupFormOptionsTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/form-options/teams", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string][]wfconfig.FormOptionEntry
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if _, ok := resp["teams"]; !ok {
		t.Fatal("expected 'teams' key in response")
	}
}

func TestGetFormOptionCategory_UnknownCategory_Returns404(t *testing.T) {
	loadTestFormOptions()
	defer resetFormOptions()

	router := setupFormOptionsTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/form-options/unknown", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["error"] == "" {
		t.Fatal("expected error message in response")
	}
}

func TestGetFormOptionCategory_NilConfig_Returns500(t *testing.T) {
	resetFormOptions()

	router := setupFormOptionsTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/form-options/services", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func TestGetFormOptionCategory_AllValidCategories(t *testing.T) {
	loadTestFormOptions()
	defer resetFormOptions()

	validCategories := []string{
		"services", "teams", "severities", "customers",
		"environments", "regions", "sources", "causes",
		"solutions", "components", "stakeholders",
	}

	router := setupFormOptionsTestRouter()

	for _, cat := range validCategories {
		t.Run(cat, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/form-options/"+cat, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("category %q: expected status 200, got %d", cat, w.Code)
			}

			var resp map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Errorf("category %q: failed to parse response: %v", cat, err)
			}

			if _, ok := resp[cat]; !ok {
				t.Errorf("category %q: expected key %q in response", cat, cat)
			}
		})
	}
}

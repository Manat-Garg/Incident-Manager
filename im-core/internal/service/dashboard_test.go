package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func buildTestWorkflow() *wfconfig.WorkflowConfig {
	return &wfconfig.WorkflowConfig{
		Name:         "test",
		InitialState: "investigating",
		States: []wfconfig.State{
			{Name: "investigating", Label: "Investigating"},
			{Name: "mitigating", Label: "Mitigating"},
			{Name: "resolved", Label: "Resolved"},
			{Name: "closed", Label: "Closed", IsTerminal: true},
		},
		Transitions: []wfconfig.Transition{
			{From: "investigating", To: "mitigating", TimingKey: "mitigated_at"},
			{From: "mitigating", To: "resolved", TimingKey: "resolved_at"},
			{From: "resolved", To: "closed"},
		},
		TimingLabels: map[string]string{
			"mitigated_at": "MTTM",
			"resolved_at":  "MTTR",
		},
	}
}

func TestTerminalStateNames(t *testing.T) {
	wf := buildTestWorkflow()
	svc := NewDashboardService(nil, wf)

	terminals := svc.terminalStateNames()
	if len(terminals) != 1 {
		t.Fatalf("expected 1 terminal state, got %d", len(terminals))
	}
	if terminals[0] != "closed" {
		t.Fatalf("expected 'closed', got %s", terminals[0])
	}
}

func TestTerminalStateNames_NoTerminal(t *testing.T) {
	wf := &wfconfig.WorkflowConfig{
		Name: "test",
		States: []wfconfig.State{
			{Name: "investigating"},
			{Name: "resolved"},
		},
	}
	svc := NewDashboardService(nil, wf)

	terminals := svc.terminalStateNames()
	if len(terminals) != 0 {
		t.Fatalf("expected 0 terminal states, got %d", len(terminals))
	}
}

func TestTerminalStateNames_NilWorkflow(t *testing.T) {
	svc := NewDashboardService(nil, nil)

	terminals := svc.terminalStateNames()
	if len(terminals) != 0 {
		t.Fatalf("expected 0 terminal states for nil workflow, got %d", len(terminals))
	}
}

func TestTimingKeyToStateMap(t *testing.T) {
	wf := buildTestWorkflow()
	svc := NewDashboardService(nil, wf)

	m := svc.buildTimingKeyToStateMap()

	if m["mitigated_at"] != "mitigating" {
		t.Fatalf("expected mitigated_at->mitigating, got %s", m["mitigated_at"])
	}
	if m["resolved_at"] != "resolved" {
		t.Fatalf("expected resolved_at->resolved, got %s", m["resolved_at"])
	}
}

func TestTimingKeyToStateMap_NilWorkflow(t *testing.T) {
	svc := NewDashboardService(nil, nil)

	m := svc.buildTimingKeyToStateMap()
	if m != nil {
		t.Fatal("expected nil map for nil workflow")
	}
}

func TestStartOfDayUTC(t *testing.T) {
	tests := []struct {
		name     string
		input    time.Time
		expected time.Time
	}{
		{
			name:     "midnight",
			input:    time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
			expected: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "afternoon",
			input:    time.Date(2025, 6, 1, 14, 30, 45, 123456789, time.UTC),
			expected: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "end of day",
			input:    time.Date(2025, 6, 1, 23, 59, 59, 999999999, time.UTC),
			expected: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := startOfDayUTC(tc.input)
			if !result.Equal(tc.expected) {
				t.Fatalf("expected %v, got %v", tc.expected, result)
			}
		})
	}
}

func TestRoundTo2(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
	}{
		{1.234, 1.23},
		{1.235, 1.24},
		{1.236, 1.24},
		{0.0, 0.0},
		{100.999, 101.0},
		{1234.567, 1234.57},
	}

	for _, tc := range tests {
		result := roundTo2(tc.input)
		if result != tc.expected {
			t.Errorf("roundTo2(%v) = %v, want %v", tc.input, result, tc.expected)
		}
	}
}

func TestDefaultAggregationWindow(t *testing.T) {
	window := DefaultAggregationWindow()

	if window.Until.Before(window.Since) {
		t.Fatal("Until should be after Since")
	}

	expectedDuration := 30 * 24 * time.Hour
	actualDuration := window.Until.Sub(window.Since)

	// Allow 1 second tolerance for test execution time
	if actualDuration < expectedDuration-time.Second || actualDuration > expectedDuration+time.Second {
		t.Fatalf("expected ~30 day window, got %v", actualDuration)
	}
}

func TestComputeWorkflowMetrics_AlwaysReturnsAllConfigured(t *testing.T) {
	wf := buildTestWorkflow()
	svc := NewDashboardService(nil, wf)

	window := DefaultAggregationWindow()
	metrics, err := svc.computeWorkflowMetrics(window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must return all configured timing_labels (2 metrics)
	if len(metrics) != 2 {
		t.Fatalf("expected 2 metrics, got %d", len(metrics))
	}

	// Verify both configured metrics are present
	keys := make(map[string]bool)
	for _, m := range metrics {
		keys[m.Key] = true
	}
	if !keys["mitigated_at"] {
		t.Fatal("missing mitigated_at metric")
	}
	if !keys["resolved_at"] {
		t.Fatal("missing resolved_at metric")
	}

	// With no DB, values should be nil (no data)
	for _, m := range metrics {
		if m.Value != nil {
			t.Errorf("expected nil value for %s with no DB, got %v", m.Key, m.Value)
		}
		if m.Samples != 0 {
			t.Errorf("expected 0 samples for %s with no DB, got %d", m.Key, m.Samples)
		}
	}
}

func TestComputeWorkflowMetrics_CustomMetricNames(t *testing.T) {
	wf := &wfconfig.WorkflowConfig{
		Name:         "custom",
		InitialState: "new",
		States: []wfconfig.State{
			{Name: "new"},
			{Name: "in_progress"},
			{Name: "done", IsTerminal: true},
		},
		Transitions: []wfconfig.Transition{
			{From: "new", To: "in_progress", TimingKey: "first_response"},
			{From: "in_progress", To: "done", TimingKey: "escalation"},
		},
		TimingLabels: map[string]string{
			"first_response": "Time To First Response",
			"escalation":     "Time To Escalation",
		},
	}
	svc := NewDashboardService(nil, wf)

	window := DefaultAggregationWindow()
	metrics, err := svc.computeWorkflowMetrics(window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(metrics) != 2 {
		t.Fatalf("expected 2 metrics, got %d", len(metrics))
	}

	labels := make(map[string]string)
	for _, m := range metrics {
		labels[m.Key] = m.Label
	}

	if labels["first_response"] != "Time To First Response" {
		t.Fatalf("expected 'Time To First Response', got %s", labels["first_response"])
	}
	if labels["escalation"] != "Time To Escalation" {
		t.Fatalf("expected 'Time To Escalation', got %s", labels["escalation"])
	}
}

func TestComputeWorkflowMetrics_NilWorkflow(t *testing.T) {
	svc := NewDashboardService(nil, nil)

	window := DefaultAggregationWindow()
	metrics, err := svc.computeWorkflowMetrics(window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if metrics != nil {
		t.Fatal("expected nil metrics for nil workflow")
	}
}

func TestComputeWorkflowMetrics_EmptyTimingLabels(t *testing.T) {
	wf := &wfconfig.WorkflowConfig{
		Name:         "empty",
		InitialState: "new",
		States: []wfconfig.State{
			{Name: "new"},
			{Name: "done", IsTerminal: true},
		},
		Transitions:  []wfconfig.Transition{},
		TimingLabels: map[string]string{},
	}
	svc := NewDashboardService(nil, wf)

	window := DefaultAggregationWindow()
	metrics, err := svc.computeWorkflowMetrics(window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(metrics) != 0 {
		t.Fatalf("expected 0 metrics for empty timing_labels, got %d", len(metrics))
	}
}

func TestWorkflowMetric_NullValueHandling(t *testing.T) {
	wf := buildTestWorkflow()
	svc := NewDashboardService(nil, wf)

	window := DefaultAggregationWindow()
	metrics, err := svc.computeWorkflowMetrics(window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// All metrics should have null values with no DB connection
	for _, m := range metrics {
		if m.Value != nil {
			t.Errorf("metric %s should have null value, got %v", m.Key, m.Value)
		}
		if m.Label == "" {
			t.Errorf("metric %s should have a label", m.Key)
		}
		if m.Unit != "seconds" {
			t.Errorf("metric %s should have 'seconds' unit, got %s", m.Key, m.Unit)
		}
	}
}

func TestComputeWorkflowMetrics_PreservesWorkflowOrder(t *testing.T) {
	wf := &wfconfig.WorkflowConfig{
		Name:         "ordered",
		InitialState: "new",
		States: []wfconfig.State{
			{Name: "new"},
			{Name: "detected"},
			{Name: "acknowledged"},
			{Name: "mitigating"},
			{Name: "resolved", IsTerminal: true},
		},
		Transitions: []wfconfig.Transition{
			{From: "new", To: "detected", TimingKey: "detected_at"},
			{From: "detected", To: "acknowledged", TimingKey: "ack_at"},
			{From: "acknowledged", To: "mitigating", TimingKey: "mitigated_at"},
			{From: "mitigating", To: "resolved", TimingKey: "resolved_at"},
		},
		TimingLabels: map[string]string{
			"detected_at":  "MTTD",
			"ack_at":       "MTTA",
			"mitigated_at": "MTTM",
			"resolved_at":  "MTTR",
		},
	}
	svc := NewDashboardService(nil, wf)

	window := DefaultAggregationWindow()
	metrics, err := svc.computeWorkflowMetrics(window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(metrics) != 4 {
		t.Fatalf("expected 4 metrics, got %d", len(metrics))
	}

	expectedOrder := []string{"detected_at", "ack_at", "mitigated_at", "resolved_at"}
	for i, m := range metrics {
		if m.Key != expectedOrder[i] {
			t.Errorf("metric[%d] key = %s, want %s (order mismatch)", i, m.Key, expectedOrder[i])
		}
	}
}

func TestComputeTrends_ReturnsSixMonthsWhenDataMissing(t *testing.T) {
	db := newDashboardTestDB(t)
	svc := NewDashboardService(db, buildTestWorkflow())

	trends, err := svc.computeTrends(DashboardAggregationWindow{
		Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("compute trends: %v", err)
	}

	assertTrend(t, trends.IncidentVolume, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
	assertTrend(t, trends.CustomersImpacted, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
	for _, severity := range dashboardTrendSeverities {
		assertTrend(t, trends.IncidentVolumeBySeverity[severity], []MonthlyTrendPoint{
			{Month: "Jan", Count: 0},
			{Month: "Feb", Count: 0},
			{Month: "Mar", Count: 0},
			{Month: "Apr", Count: 0},
			{Month: "May", Count: 0},
			{Month: "Jun", Count: 0},
		})
	}
}

func TestComputeTrends_GroupsIncidentsIntoCorrectMonth(t *testing.T) {
	db := newDashboardTestDB(t)
	insertDashboardIncident(t, db, "INC-001", time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), nil, nil)
	insertDashboardIncident(t, db, "INC-002", time.Date(2026, 3, 31, 23, 59, 0, 0, time.UTC), nil, nil)
	insertDashboardIncident(t, db, "INC-003", time.Date(2026, 3, 15, 8, 0, 0, 0, time.UTC), nil, nil)
	insertDashboardIncident(t, db, "INC-004", time.Date(2025, 12, 31, 23, 59, 0, 0, time.UTC), nil, nil)

	svc := NewDashboardService(db, buildTestWorkflow())
	trends, err := svc.computeTrends(DashboardAggregationWindow{
		Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("compute trends: %v", err)
	}

	assertTrend(t, trends.IncidentVolume, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 1},
		{Month: "Mar", Count: 2},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
}

func TestComputeTrends_IncidentVolumeBySeverity(t *testing.T) {
	db := newDashboardTestDB(t)
	insertDashboardIncidentWithSeverity(t, db, "INC-001", time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC), "SEV0", nil, nil)
	insertDashboardIncidentWithSeverity(t, db, "INC-002", time.Date(2026, 3, 3, 10, 0, 0, 0, time.UTC), "P0", nil, nil)
	insertDashboardIncidentWithSeverity(t, db, "INC-003", time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC), "SEV1", nil, nil)
	insertDashboardIncidentWithSeverity(t, db, "INC-004", time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC), "SEV2", nil, nil)
	insertDashboardIncidentWithSeverity(t, db, "INC-005", time.Date(2026, 6, 6, 10, 0, 0, 0, time.UTC), "SEV3", nil, nil)

	svc := NewDashboardService(db, buildTestWorkflow())
	trends, err := svc.computeTrends(DashboardAggregationWindow{
		Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("compute trends: %v", err)
	}

	assertTrend(t, trends.IncidentVolume, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 3},
		{Month: "Apr", Count: 1},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 1},
	})
	assertTrend(t, trends.IncidentVolumeBySeverity["SEV0"], []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 2},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
	assertTrend(t, trends.IncidentVolumeBySeverity["SEV1"], []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 1},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
	assertTrend(t, trends.IncidentVolumeBySeverity["SEV2"], []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 1},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
	assertTrend(t, trends.IncidentVolumeBySeverity["SEV3"], []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 1},
	})
}

func TestComputeTrends_CustomersImpactedUsesMetadataNotCustomerID(t *testing.T) {
	db := newDashboardTestDB(t)
	insertDashboardIncident(t, db, "INC-001", time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC), strPtr("column-only"), nil)
	insertDashboardIncident(t, db, "INC-002", time.Date(2026, 5, 3, 10, 0, 0, 0, time.UTC), strPtr("ignored-column"), metadataWithExtendedDetails(map[string]any{
		"customers": []string{"Acme"},
	}))

	svc := NewDashboardService(db, buildTestWorkflow())
	trends, err := svc.computeTrends(DashboardAggregationWindow{
		Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("compute trends: %v", err)
	}

	assertTrend(t, trends.CustomersImpacted, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 1},
		{Month: "Jun", Count: 0},
	})
	assertTrend(t, trends.IncidentVolumeBySeverity["SEV3"], []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 2},
		{Month: "Jun", Count: 0},
	})
}

func TestComputeTrends_CustomersImpactedFlattensArraysAndCountsDistinct(t *testing.T) {
	db := newDashboardTestDB(t)
	insertDashboardIncident(t, db, "INC-001", time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC), nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"A", "B", " a "},
	}))
	insertDashboardIncident(t, db, "INC-002", time.Date(2026, 5, 3, 10, 0, 0, 0, time.UTC), nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"A"},
	}))
	insertDashboardIncident(t, db, "INC-003", time.Date(2026, 5, 4, 10, 0, 0, 0, time.UTC), nil, metadataWithExtendedDetails(map[string]any{
		"customer": "C",
	}))

	svc := NewDashboardService(db, buildTestWorkflow())
	trends, err := svc.computeTrends(DashboardAggregationWindow{
		Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("compute trends: %v", err)
	}

	assertTrend(t, trends.CustomersImpacted, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 0},
		{Month: "May", Count: 3},
		{Month: "Jun", Count: 0},
	})
}

func TestComputeTrends_CustomersImpactedIgnoresMissingAndEmptyMetadataCustomers(t *testing.T) {
	db := newDashboardTestDB(t)
	insertDashboardIncident(t, db, "INC-001", time.Date(2026, 4, 2, 10, 0, 0, 0, time.UTC), nil, nil)
	insertDashboardIncident(t, db, "INC-002", time.Date(2026, 4, 3, 10, 0, 0, 0, time.UTC), nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"", "   "},
	}))
	insertDashboardIncident(t, db, "INC-003", time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC), nil, metadataWithExtendedDetails(map[string]any{
		"customer": "",
	}))
	insertDashboardIncident(t, db, "INC-004", time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC), nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"cust-a"},
	}))

	svc := NewDashboardService(db, buildTestWorkflow())
	trends, err := svc.computeTrends(DashboardAggregationWindow{
		Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("compute trends: %v", err)
	}

	assertTrend(t, trends.CustomersImpacted, []MonthlyTrendPoint{
		{Month: "Jan", Count: 0},
		{Month: "Feb", Count: 0},
		{Month: "Mar", Count: 0},
		{Month: "Apr", Count: 1},
		{Month: "May", Count: 0},
		{Month: "Jun", Count: 0},
	})
}

func newDashboardTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.Incident{}); err != nil {
		t.Fatalf("migrate incidents: %v", err)
	}
	return db
}

func insertDashboardIncident(t *testing.T, db *gorm.DB, displayID string, createdAt time.Time, customerID *string, metadata datatypes.JSONMap) {
	t.Helper()
	insertDashboardIncidentWithSeverity(t, db, displayID, createdAt, "P3", customerID, metadata)
}

func insertDashboardIncidentWithSeverity(t *testing.T, db *gorm.DB, displayID string, createdAt time.Time, severity string, customerID *string, metadata datatypes.JSONMap) {
	t.Helper()

	incident := models.Incident{
		ID:           uuid.New(),
		DisplayID:    displayID,
		Title:        displayID,
		Description:  "test incident",
		Severity:     severity,
		CurrentState: "investigating",
		WorkflowName: "test",
		Service:      "api",
		Team:         "platform",
		CustomerID:   customerID,
		Metadata:     metadata,
		CreatedBy:    uuid.New(),
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
	if err := db.Create(&incident).Error; err != nil {
		t.Fatalf("insert incident %s: %v", displayID, err)
	}
}

func assertTrend(t *testing.T, got, want []MonthlyTrendPoint) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("trend length = %d, want %d; got %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("trend[%d] = %#v, want %#v; full trend %#v", i, got[i], want[i], got)
		}
	}
}

func strPtr(v string) *string {
	return &v
}

func metadataWithExtendedDetails(details map[string]any) datatypes.JSONMap {
	return datatypes.JSONMap{"extended_details": details}
}

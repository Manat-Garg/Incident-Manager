package service

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestComputeTrends_PostgresBranches(t *testing.T) {
	dsn := os.Getenv("IM_CORE_POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("set IM_CORE_POSTGRES_TEST_DSN to run Postgres dashboard trends coverage")
	}

	adminDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	sqlDB, err := adminDB.DB()
	if err != nil {
		t.Fatalf("get postgres db: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	schema := "dashboard_trends_" + strings.ReplaceAll(uuid.NewString(), "-", "_")
	if err := adminDB.Exec(fmt.Sprintf("CREATE SCHEMA %s", schema)).Error; err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		if err := adminDB.Exec(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schema)).Error; err != nil {
			t.Logf("drop schema %s: %v", schema, err)
		}
	})

	err = adminDB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(fmt.Sprintf("SET LOCAL search_path TO %s, public", schema)).Error; err != nil {
			return fmt.Errorf("set search_path: %w", err)
		}
		if err := tx.AutoMigrate(&models.Incident{}); err != nil {
			return fmt.Errorf("migrate incidents: %w", err)
		}

		seedPostgresTrendIncidents(t, tx)

		svc := NewDashboardService(tx, buildTestWorkflow())
		trends, err := svc.computeTrends(DashboardAggregationWindow{
			Until: time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC),
		})
		if err != nil {
			return fmt.Errorf("compute trends: %w", err)
		}

		assertTrend(t, trends.IncidentVolume, []MonthlyTrendPoint{
			{Month: "Jan", Count: 0},
			{Month: "Feb", Count: 1},
			{Month: "Mar", Count: 4},
			{Month: "Apr", Count: 1},
			{Month: "May", Count: 4},
			{Month: "Jun", Count: 1},
		})
		assertTrend(t, trends.IncidentVolumeBySeverity["SEV0"], []MonthlyTrendPoint{
			{Month: "Jan", Count: 0},
			{Month: "Feb", Count: 1},
			{Month: "Mar", Count: 0},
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
			{Month: "Mar", Count: 1},
			{Month: "Apr", Count: 0},
			{Month: "May", Count: 0},
			{Month: "Jun", Count: 0},
		})
		assertTrend(t, trends.IncidentVolumeBySeverity["SEV3"], []MonthlyTrendPoint{
			{Month: "Jan", Count: 0},
			{Month: "Feb", Count: 0},
			{Month: "Mar", Count: 1},
			{Month: "Apr", Count: 1},
			{Month: "May", Count: 4},
			{Month: "Jun", Count: 1},
		})
		assertTrend(t, trends.CustomersImpacted, []MonthlyTrendPoint{
			{Month: "Jan", Count: 0},
			{Month: "Feb", Count: 1},
			{Month: "Mar", Count: 3},
			{Month: "Apr", Count: 1},
			{Month: "May", Count: 3},
			{Month: "Jun", Count: 1},
		})

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedPostgresTrendIncidents(t *testing.T, db *gorm.DB) {
	t.Helper()

	insertDashboardIncidentWithSeverity(t, db, "PG-OUTSIDE", time.Date(2025, 12, 31, 23, 59, 0, 0, time.UTC), "SEV0", nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"outside-window"},
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-FEB-SEV0", time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), "SEV0", nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"Feb Customer"},
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAR-SEV1", time.Date(2026, 3, 10, 8, 0, 0, 0, time.UTC), "P1", nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"Acme", " acme ", "", "   "},
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAR-SEV2", time.Date(2026, 3, 11, 8, 0, 0, 0, time.UTC), "medium", nil, metadataWithExtendedDetails(map[string]any{
		"customers": "Beta",
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAR-SEV3", time.Date(2026, 3, 12, 8, 0, 0, 0, time.UTC), "low", nil, metadataWithExtendedDetails(map[string]any{
		"customer": []string{"Gamma", "BETA"},
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAR-UNKNOWN", time.Date(2026, 3, 13, 8, 0, 0, 0, time.UTC), "major", nil, metadataWithExtendedDetails(map[string]any{
		"customer": "Gamma",
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-APR-SEV3", time.Date(2026, 4, 30, 23, 59, 0, 0, time.UTC), "SEV3", nil, metadataWithExtendedDetails(map[string]any{
		"customer": "Delta",
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAY-1", time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC), "P3", nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"Acme", "Echo"},
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAY-2", time.Date(2026, 5, 3, 10, 0, 0, 0, time.UTC), "P3", nil, metadataWithExtendedDetails(map[string]any{
		"customers": "echo",
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAY-3", time.Date(2026, 5, 4, 10, 0, 0, 0, time.UTC), "P3", nil, metadataWithExtendedDetails(map[string]any{
		"customer": []string{"Foxtrot", ""},
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-MAY-4", time.Date(2026, 5, 5, 10, 0, 0, 0, time.UTC), "P3", nil, nil)
	insertDashboardIncidentWithSeverity(t, db, "PG-JUN-SEV3", time.Date(2026, 6, 30, 23, 59, 0, 0, time.UTC), "P3", nil, metadataWithExtendedDetails(map[string]any{
		"customer": "Juliet",
	}))
	insertDashboardIncidentWithSeverity(t, db, "PG-END-EXCLUDED", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), "SEV0", nil, metadataWithExtendedDetails(map[string]any{
		"customers": []string{"after-window"},
	}))
}

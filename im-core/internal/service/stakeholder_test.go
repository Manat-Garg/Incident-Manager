package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupStakeholderTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.IncidentStakeholder{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func addStakeholder(t *testing.T, db *gorm.DB, incidentID uuid.UUID, userID, email string) {
	t.Helper()
	sh := models.IncidentStakeholder{
		ID:          uuid.New(),
		IncidentID:  incidentID,
		UserID:      userID,
		DisplayName: "Test User",
		Email:       email,
		AddedBy:     "admin",
		AddedAt:     time.Now().UTC(),
	}
	if err := db.Create(&sh).Error; err != nil {
		t.Fatalf("failed to seed stakeholder: %v", err)
	}
}

func TestIsAssignedStakeholder(t *testing.T) {
	ctx := context.Background()

	t.Run("no stakeholders → hasAny false, not member", func(t *testing.T) {
		db := setupStakeholderTestDB(t)
		svc := NewStakeholderService(db)

		isMember, hasAny, err := svc.IsAssignedStakeholder(ctx, uuid.New(), "oid-1", "user@example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if isMember {
			t.Errorf("expected isMember=false")
		}
		if hasAny {
			t.Errorf("expected hasAny=false")
		}
	})

	t.Run("match by user_oid", func(t *testing.T) {
		db := setupStakeholderTestDB(t)
		svc := NewStakeholderService(db)
		incidentID := uuid.New()
		addStakeholder(t, db, incidentID, "oid-123", "owner@example.com")

		isMember, hasAny, err := svc.IsAssignedStakeholder(ctx, incidentID, "oid-123", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !isMember || !hasAny {
			t.Errorf("expected isMember=true hasAny=true, got isMember=%v hasAny=%v", isMember, hasAny)
		}
	})

	t.Run("match by email is case-insensitive", func(t *testing.T) {
		db := setupStakeholderTestDB(t)
		svc := NewStakeholderService(db)
		incidentID := uuid.New()
		addStakeholder(t, db, incidentID, "oid-123", "Owner@Example.com")

		isMember, hasAny, err := svc.IsAssignedStakeholder(ctx, incidentID, "different-oid", "owner@example.COM")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !isMember || !hasAny {
			t.Errorf("expected match by email, got isMember=%v hasAny=%v", isMember, hasAny)
		}
	})

	t.Run("has stakeholders but user is not one → hasAny true, not member", func(t *testing.T) {
		db := setupStakeholderTestDB(t)
		svc := NewStakeholderService(db)
		incidentID := uuid.New()
		addStakeholder(t, db, incidentID, "oid-owner", "owner@example.com")

		isMember, hasAny, err := svc.IsAssignedStakeholder(ctx, incidentID, "oid-outsider", "outsider@example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if isMember {
			t.Errorf("expected isMember=false for outsider")
		}
		if !hasAny {
			t.Errorf("expected hasAny=true (incident has stakeholders)")
		}
	})

	t.Run("empty oid and email never matches blank stakeholder fields", func(t *testing.T) {
		db := setupStakeholderTestDB(t)
		svc := NewStakeholderService(db)
		incidentID := uuid.New()
		// Stakeholder with an email but the caller supplies nothing identifiable.
		addStakeholder(t, db, incidentID, "oid-owner", "owner@example.com")

		isMember, hasAny, err := svc.IsAssignedStakeholder(ctx, incidentID, "  ", "  ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if isMember {
			t.Errorf("expected isMember=false when caller has no identity")
		}
		if !hasAny {
			t.Errorf("expected hasAny=true")
		}
	})
}

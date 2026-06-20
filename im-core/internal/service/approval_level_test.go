package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupChainDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Incident{},
		&models.RCA{},
		&models.ApprovalLevel{},
		&models.RCALevelApproval{},
		&models.IncidentStakeholder{},
		&models.TimelineEntry{},
		&models.IntegrationJob{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func mkIncident(t *testing.T, db *gorm.DB, state string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	now := time.Now().UTC()
	if err := db.Create(&models.Incident{
		ID: id, Title: "test", Severity: "SEV1", CurrentState: state,
		WorkflowName: "wf", Service: "svc", Team: "team", CreatedBy: uuid.New(),
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("create incident: %v", err)
	}
	if err := db.Create(&models.RCA{
		ID: uuid.New(), IncidentID: id,
		Content: datatypes.JSONMap{"summary": "root cause here"},
		Status:  string(models.RCAStatusDraft), CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("create rca: %v", err)
	}
	return id
}

func owner(name, email string) AddStakeholderEntry {
	return AddStakeholderEntry{UserID: uuid.NewString(), DisplayName: name, Email: email}
}

func rcaStatus(t *testing.T, db *gorm.DB, incidentID uuid.UUID) string {
	t.Helper()
	var r models.RCA
	if err := db.Where("incident_id = ?", incidentID).First(&r).Error; err != nil {
		t.Fatalf("load rca: %v", err)
	}
	return r.Status
}

func TestApprovalChain(t *testing.T) {
	ctx := context.Background()

	t.Run("single level approval sets RCA approved", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")

		if _, err := svc.AddLevel(ctx, inc, "admin"); err != nil {
			t.Fatalf("AddLevel: %v", err)
		}
		a := owner("Alice", "alice@x.com")
		if _, err := svc.AddOwners(ctx, inc, 1, []AddStakeholderEntry{a}, "admin"); err != nil {
			t.Fatalf("AddOwners: %v", err)
		}
		out, err := svc.ApproveLevel(ctx, inc, 1, a.UserID, a.Email, a.DisplayName)
		if err != nil {
			t.Fatalf("ApproveLevel: %v", err)
		}
		if !out.IsHighest {
			t.Errorf("expected IsHighest=true for the only level")
		}
		if rcaStatus(t, db, inc) != string(models.RCAStatusApproved) {
			t.Errorf("expected RCA approved after highest-level approval")
		}
		chain, _ := svc.GetChain(ctx, inc)
		if !chain.HighestApproved {
			t.Errorf("expected chain.HighestApproved=true")
		}
	})

	t.Run("cannot add a level when current top has no owners", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		if _, err := svc.AddLevel(ctx, inc, "admin"); err != nil {
			t.Fatalf("AddLevel 1: %v", err)
		}
		_, err := svc.AddLevel(ctx, inc, "admin")
		if !errors.Is(err, ErrPrevLevelEmpty) {
			t.Errorf("expected ErrPrevLevelEmpty, got %v", err)
		}
	})

	t.Run("sequential gate + already-approved", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		b := owner("Bob", "bob@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 2, b)

		// L2 before L1 → blocked
		if _, err := svc.ApproveLevel(ctx, inc, 2, b.UserID, b.Email, b.DisplayName); !errors.Is(err, ErrLowerLevelsPending) {
			t.Errorf("expected ErrLowerLevelsPending, got %v", err)
		}
		// L1 ok, intermediate
		out, err := svc.ApproveLevel(ctx, inc, 1, a.UserID, a.Email, a.DisplayName)
		if err != nil {
			t.Fatalf("approve L1: %v", err)
		}
		if out.IsHighest || !out.HasNextLevel {
			t.Errorf("L1 should be intermediate with a next level")
		}
		if rcaStatus(t, db, inc) != string(models.RCAStatusDraft) {
			t.Errorf("RCA must remain draft until highest approved")
		}
		// L1 again → already done
		if _, err := svc.ApproveLevel(ctx, inc, 1, a.UserID, a.Email, a.DisplayName); !errors.Is(err, ErrLevelAlreadyDone) {
			t.Errorf("expected ErrLevelAlreadyDone, got %v", err)
		}
		// L2 → highest
		out2, err := svc.ApproveLevel(ctx, inc, 2, b.UserID, b.Email, b.DisplayName)
		if err != nil {
			t.Fatalf("approve L2: %v", err)
		}
		if !out2.IsHighest {
			t.Errorf("L2 should be highest")
		}
		if rcaStatus(t, db, inc) != string(models.RCAStatusApproved) {
			t.Errorf("RCA should be approved after highest")
		}
	})

	t.Run("non-owner cannot approve", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		if _, err := svc.ApproveLevel(ctx, inc, 1, "outsider-oid", "outsider@x.com", "Outsider"); !errors.Is(err, ErrNotLevelOwner) {
			t.Errorf("expected ErrNotLevelOwner, got %v", err)
		}
	})

	t.Run("approve by email match (cross-tenant oid)", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		// Different oid, same email (case-insensitive) → should match.
		if _, err := svc.ApproveLevel(ctx, inc, 1, "different-oid", "ALICE@x.com", "Alice"); err != nil {
			t.Errorf("expected email match to approve, got %v", err)
		}
	})

	t.Run("same person cannot be in two levels", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		mustAddLevel(t, svc, ctx, inc)
		if _, err := svc.AddOwners(ctx, inc, 2, []AddStakeholderEntry{a}, "admin"); !errors.Is(err, ErrOwnerExists) {
			t.Errorf("expected ErrOwnerExists, got %v", err)
		}
	})

	t.Run("edit mid-chain marks next approval as edited", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		b := owner("Bob", "bob@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 2, b)

		out1, _ := svc.ApproveLevel(ctx, inc, 1, a.UserID, a.Email, a.DisplayName)
		if out1.WasEdited {
			t.Errorf("first approval should not be marked edited")
		}
		if err := svc.MarkEdited(ctx, inc); err != nil {
			t.Fatalf("MarkEdited: %v", err)
		}
		out2, _ := svc.ApproveLevel(ctx, inc, 2, b.UserID, b.Email, b.DisplayName)
		if !out2.WasEdited {
			t.Errorf("approval after edit should be marked WasEdited")
		}
	})

	t.Run("adding a level on top reopens approval (sync to draft)", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		b := owner("Bob", "bob@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		mustApprove(t, svc, ctx, inc, 1, a)
		if rcaStatus(t, db, inc) != string(models.RCAStatusApproved) {
			t.Fatalf("expected approved after single highest level")
		}
		// Add a new highest level → RCA reverts to draft.
		mustAddLevel(t, svc, ctx, inc)
		if rcaStatus(t, db, inc) != string(models.RCAStatusDraft) {
			t.Errorf("adding a level on top should reset RCA to draft, got %s", rcaStatus(t, db, inc))
		}
		mustAddOwners(t, svc, ctx, inc, 2, b)
		mustApprove(t, svc, ctx, inc, 2, b)
		if rcaStatus(t, db, inc) != string(models.RCAStatusApproved) {
			t.Errorf("expected approved after approving new highest level")
		}
	})

	t.Run("removing top level re-derives approved status", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "resolved")
		a := owner("Alice", "alice@x.com")
		b := owner("Bob", "bob@x.com")
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 1, a)
		mustAddLevel(t, svc, ctx, inc)
		mustAddOwners(t, svc, ctx, inc, 2, b)
		mustApprove(t, svc, ctx, inc, 1, a) // L1 approved, L2 highest unapproved → draft
		if rcaStatus(t, db, inc) != string(models.RCAStatusDraft) {
			t.Fatalf("expected draft while highest unapproved")
		}
		// Cannot remove non-empty top level.
		if err := svc.RemoveLevel(ctx, inc, 2); !errors.Is(err, ErrLevelNotEmpty) {
			t.Errorf("expected ErrLevelNotEmpty, got %v", err)
		}
		// Remove owner then the level → L1 becomes highest (already approved) → approved.
		if err := svc.RemoveOwner(ctx, inc, b.UserID); err != nil {
			t.Fatalf("RemoveOwner: %v", err)
		}
		if err := svc.RemoveLevel(ctx, inc, 2); err != nil {
			t.Fatalf("RemoveLevel: %v", err)
		}
		if rcaStatus(t, db, inc) != string(models.RCAStatusApproved) {
			t.Errorf("expected approved after removing top level above an approved one")
		}
	})

	t.Run("closed incident locks the chain", func(t *testing.T) {
		db := setupChainDB(t)
		svc := NewApprovalLevelService(db)
		inc := mkIncident(t, db, "closed")
		if _, err := svc.AddLevel(ctx, inc, "admin"); !errors.Is(err, ErrIncidentClosed) {
			t.Errorf("AddLevel on closed: expected ErrIncidentClosed, got %v", err)
		}
		if _, err := svc.AddOwners(ctx, inc, 1, []AddStakeholderEntry{owner("A", "a@x.com")}, "admin"); !errors.Is(err, ErrIncidentClosed) {
			t.Errorf("AddOwners on closed: expected ErrIncidentClosed, got %v", err)
		}
		if _, err := svc.ApproveLevel(ctx, inc, 1, "o", "a@x.com", "A"); !errors.Is(err, ErrIncidentClosed) {
			t.Errorf("ApproveLevel on closed: expected ErrIncidentClosed, got %v", err)
		}
	})
}

// ── test helpers ─────────────────────────────────────────────────────────────

func mustAddLevel(t *testing.T, svc *ApprovalLevelService, ctx context.Context, inc uuid.UUID) {
	t.Helper()
	if _, err := svc.AddLevel(ctx, inc, "admin"); err != nil {
		t.Fatalf("AddLevel: %v", err)
	}
}
func mustAddOwners(t *testing.T, svc *ApprovalLevelService, ctx context.Context, inc uuid.UUID, level int, o AddStakeholderEntry) {
	t.Helper()
	if _, err := svc.AddOwners(ctx, inc, level, []AddStakeholderEntry{o}, "admin"); err != nil {
		t.Fatalf("AddOwners L%d: %v", level, err)
	}
}
func mustApprove(t *testing.T, svc *ApprovalLevelService, ctx context.Context, inc uuid.UUID, level int, o AddStakeholderEntry) {
	t.Helper()
	if _, err := svc.ApproveLevel(ctx, inc, level, o.UserID, o.Email, o.DisplayName); err != nil {
		t.Fatalf("ApproveLevel L%d: %v", level, err)
	}
}

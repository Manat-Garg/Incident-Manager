package worker

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestIncidentHasBridgeURL(t *testing.T) {
	cases := []struct {
		name    string
		bridges []models.Bridge
		want    bool
	}{
		{"no bridges", nil, false},
		{"bridge with empty URL", []models.Bridge{{ID: uuid.New(), URL: ""}}, false},
		{"bridge with URL", []models.Bridge{{ID: uuid.New(), URL: "https://teams.microsoft.com/x"}}, true},
		{
			"first empty, second populated",
			[]models.Bridge{{ID: uuid.New(), URL: ""}, {ID: uuid.New(), URL: "https://teams.microsoft.com/y"}},
			true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			incident := &models.Incident{ID: uuid.New(), Bridges: tc.bridges}
			if got := incidentHasBridgeURL(incident); got != tc.want {
				t.Errorf("incidentHasBridgeURL = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFinalCommentIdempotency(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&models.Incident{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	w := &IntegrationWorker{db: db}
	incidentID := uuid.New()

	// 1. Initially it should not be posted
	if w.finalCommentPosted(incidentID) {
		t.Error("expected finalCommentPosted to be false initially")
	}

	// 2. Create the incident
	incident := models.Incident{
		ID:        incidentID,
		Title:     "Test",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.Create(&incident).Error; err != nil {
		t.Fatalf("failed to create incident: %v", err)
	}

	// 3. Mark it as posted
	if err := w.updateFinalCommentMetadata(&incident); err != nil {
		t.Fatalf("failed to update final comment metadata: %v", err)
	}

	// 4. Now it should be posted
	if !w.finalCommentPosted(incidentID) {
		t.Error("expected finalCommentPosted to be true after update")
	}
}

func TestRCALevelApprovedIdempotency(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&models.RCALevelApproval{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	incidentID := uuid.New()
	level := 2

	// 1. Create a level approval record (CommentPostedAt is nil initially)
	approval := models.RCALevelApproval{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Level:      level,
		ApprovedBy: "user@example.com",
		ApprovedAt: time.Now(),
	}
	if err := db.Create(&approval).Error; err != nil {
		t.Fatalf("failed to create level approval: %v", err)
	}

	// Check that we can read it and CommentPostedAt is nil
	var gotApproval models.RCALevelApproval
	if err := db.Where("incident_id = ? AND level = ?", incidentID, level).First(&gotApproval).Error; err != nil {
		t.Fatalf("failed to query: %v", err)
	}
	if gotApproval.CommentPostedAt != nil {
		t.Error("expected CommentPostedAt to be nil initially")
	}

	// 2. Mock a job execution where we update CommentPostedAt
	now := time.Now().UTC()
	if err := db.Model(&gotApproval).Update("comment_posted_at", &now).Error; err != nil {
		t.Fatalf("failed to update comment_posted_at: %v", err)
	}

	// 3. Verify it is now not nil
	if err := db.Where("incident_id = ? AND level = ?", incidentID, level).First(&gotApproval).Error; err != nil {
		t.Fatalf("failed to query: %v", err)
	}
	if gotApproval.CommentPostedAt == nil {
		t.Error("expected CommentPostedAt to be non-nil after update")
	}
}

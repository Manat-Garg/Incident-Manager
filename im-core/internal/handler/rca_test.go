package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupRCAHandlerTest(t *testing.T) (*gorm.DB, *RCAHandler) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Incident{},
		&models.IncidentStakeholder{},
		&models.RCA{},
		&models.TimelineEntry{},
		&models.ApprovalLevel{},
		&models.RCALevelApproval{},
	); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// registry is nil → no Jira job side effect, which keeps the test focused on
	// the stakeholder gate.
	h := &RCAHandler{
		db:          db,
		service:     service.NewRCAService(db),
		stakeholder: service.NewStakeholderService(db),
		registry:    nil,
	}
	return db, h
}

func seedApprovableRCA(t *testing.T, db *gorm.DB, incidentID uuid.UUID) {
	t.Helper()
	inc := models.Incident{
		ID:        incidentID,
		Title:     "Test Incident",
		Severity:  "SEV1",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.Create(&inc).Error; err != nil {
		t.Fatalf("failed to seed Incident: %v", err)
	}

	rca := models.RCA{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Content:    map[string]any{"summary": "root cause found"},
		Status:     string(models.RCAStatusDraft),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := db.Create(&rca).Error; err != nil {
		t.Fatalf("failed to seed RCA: %v", err)
	}
}

func seedStakeholder(t *testing.T, db *gorm.DB, incidentID uuid.UUID, userID, email string) {
	t.Helper()
	sh := models.IncidentStakeholder{
		ID:          uuid.New(),
		IncidentID:  incidentID,
		UserID:      userID,
		DisplayName: "Owner",
		Email:       email,
		AddedBy:     "admin",
		AddedAt:     time.Now().UTC(),
	}
	if err := db.Create(&sh).Error; err != nil {
		t.Fatalf("failed to seed stakeholder: %v", err)
	}
}

// newApproveContext builds a gin test context for POST /incidents/:id/rca/approve
// with the auth fields the middleware would normally set.
func newApproveContext(incidentID uuid.UUID, oid, email string) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/incidents/"+incidentID.String()+"/rca/approve", nil)
	c.Params = gin.Params{{Key: "id", Value: incidentID.String()}}
	c.Set("user_oid", oid)
	c.Set("user_email", email)
	c.Set("user_name", "Test User")
	return c, w
}

func TestApproveRCA_NoStakeholders_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, h := setupRCAHandlerTest(t)
	incidentID := uuid.New()
	seedApprovableRCA(t, db, incidentID)

	c, w := newApproveContext(incidentID, "oid-1", "user@example.com")
	h.ApproveRCA(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if got := decodeError(t, w); got != ErrNoStakeholders.Error() {
		t.Errorf("expected %q, got %q", ErrNoStakeholders.Error(), got)
	}

	// RCA must remain unapproved.
	assertRCAStatus(t, db, incidentID, string(models.RCAStatusDraft))
}

func TestApproveRCA_NonStakeholder_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, h := setupRCAHandlerTest(t)
	incidentID := uuid.New()
	seedApprovableRCA(t, db, incidentID)
	seedStakeholder(t, db, incidentID, "oid-owner", "owner@example.com")

	c, w := newApproveContext(incidentID, "oid-outsider", "outsider@example.com")
	h.ApproveRCA(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if got := decodeError(t, w); got != ErrNotStakeholder.Error() {
		t.Errorf("expected %q, got %q", ErrNotStakeholder.Error(), got)
	}
	assertRCAStatus(t, db, incidentID, string(models.RCAStatusDraft))
}

func TestApproveRCA_AssignedStakeholder_Approves(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, h := setupRCAHandlerTest(t)
	incidentID := uuid.New()
	seedApprovableRCA(t, db, incidentID)
	seedStakeholder(t, db, incidentID, "oid-owner", "owner@example.com")

	// Match by email, case-insensitively, to also exercise that path.
	c, w := newApproveContext(incidentID, "different-oid", "Owner@example.com")
	h.ApproveRCA(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	assertRCAStatus(t, db, incidentID, string(models.RCAStatusApproved))
}

func decodeError(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode body %q: %v", w.Body.String(), err)
	}
	msg, _ := body["error"].(string)
	return msg
}

func assertRCAStatus(t *testing.T, db *gorm.DB, incidentID uuid.UUID, want string) {
	t.Helper()
	var rca models.RCA
	if err := db.Where("incident_id = ?", incidentID).First(&rca).Error; err != nil {
		t.Fatalf("failed to load RCA: %v", err)
	}
	if rca.Status != want {
		t.Errorf("expected RCA status %q, got %q", want, rca.Status)
	}
}

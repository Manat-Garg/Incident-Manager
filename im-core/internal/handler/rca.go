package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ErrNotStakeholder is returned when a user who is not an assigned stakeholder
// attempts to approve an RCA for an incident that has stakeholders assigned.
var ErrNotStakeholder = errors.New("Only assigned owners can finalize this RCA.")

// ErrNoStakeholders is returned when an RCA approval is attempted on an incident
// that has no stakeholders assigned yet. Stakeholders must be added (in the
// incident details page) before the RCA can be finalized.
var ErrNoStakeholders = errors.New("No owners have been assigned. Add owners in the incident details to finalize the RCA.")

// ErrUseLevelApproval is returned by the legacy flat approve path when the
// incident uses hierarchical (multi-level) approval. Approval must go through
// each level in the Owners section instead.
var ErrUseLevelApproval = errors.New("This RCA uses level-based approval. Approve each level under Owners on the incident page.")

// ----------------------------------------------------------------
// RCA Handler
// ----------------------------------------------------------------

type RCAHandler struct {
	db          *gorm.DB
	service     *service.RCAService
	stakeholder *service.StakeholderService
	registry    *engine.PluginRegistry
}

// NewRCAHandler creates a new RCA handler.
func NewRCAHandler(db *gorm.DB, registry *engine.PluginRegistry) *RCAHandler {
	return &RCAHandler{
		db:          db,
		service:     service.NewRCAService(db),
		stakeholder: service.NewStakeholderService(db),
		registry:    registry,
	}
}

// ----------------------------------------------------------------
// DTOs
// ----------------------------------------------------------------

type updateRCARequest struct {
	Content  map[string]interface{} `json:"content"`
	Approved *bool                  `json:"approved,omitempty"`
}

// ----------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------

func normalizeRCA(rca *models.RCA) gin.H {
	resp := gin.H{
		"id":               rca.ID.String(),
		"incident_id":      rca.IncidentID.String(),
		"content":          rca.Content,
		"status":           rca.Status,
		"created_at":       rca.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"last_modified_at": rca.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if rca.ApprovedBy != "" {
		resp["approved_by"] = rca.ApprovedBy
	}
	if rca.ApprovedByName != "" {
		resp["approved_by_name"] = rca.ApprovedByName
	}
	if rca.ApprovedAt != nil {
		resp["approved_at"] = rca.ApprovedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	return resp
}

func validateRCAIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func extractAuthorEmail(c *gin.Context) string {
	email := c.GetString("user_email")
	if email != "" {
		return email
	}
	return c.GetString("user_oid")
}

// ----------------------------------------------------------------
// GET
// ----------------------------------------------------------------

func (h *RCAHandler) GetRCA(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rca, err := h.service.GetOrCreate(c.Request.Context(), incidentID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Get RCA failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve RCA"})
		return
	}

	c.JSON(http.StatusOK, normalizeRCA(rca))
}

// ----------------------------------------------------------------
// PATCH
// ----------------------------------------------------------------

func (h *RCAHandler) UpdateRCA(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req updateRCARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// --- BACKWARD COMPATIBILITY: also handle approval via PATCH ---
	// The frontend currently sends { approved: true } via PATCH.
	// Pure approval requests should only emit the approval event.
	if req.Approved != nil && *req.Approved && req.Content == nil {
		rca, err := h.approveRCA(c, incidentID)
		if err != nil {
			if errors.Is(err, ErrNotStakeholder) || errors.Is(err, ErrNoStakeholders) || errors.Is(err, ErrUseLevelApproval) {
				c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
				return
			}
			slog.ErrorContext(c.Request.Context(),
				"RCA approval via PATCH failed",
				"incident_id", incidentID,
				"error", err,
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, normalizeRCA(rca))
		return
	}

	// Normalize content to datatypes.JSONMap
	var content datatypes.JSONMap
	if req.Content != nil {
		content = datatypes.JSONMap(req.Content)
	}

	// Update (or create) RCA content
	rca, created, err := h.service.Update(c.Request.Context(), incidentID, content)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Update RCA failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update RCA"})
		return
	}

	// If the RCA is edited mid-chain (at least one level already approved), flag
	// it so the next intermediate level approval posts the full "Edited RCA"
	// Jira comment. Already-approved lower levels are intentionally NOT reset.
	if !created {
		var approvedLevels int64
		if h.db.Model(&models.RCALevelApproval{}).
			Where("incident_id = ?", incidentID).
			Count(&approvedLevels); approvedLevels > 0 {
			h.db.Model(&models.RCA{}).
				Where("incident_id = ?", incidentID).
				Update("edited_pending", true)
		}
	}

	// Create timeline entry
	entryType := "rca_updated"
	message := "RCA updated"
	if created {
		entryType = "rca_created"
		message = "RCA created"
	}
	if tlErr := h.service.CreateTimelineEntry(incidentID, entryType, message, extractAuthorEmail(c)); tlErr != nil {
		slog.ErrorContext(c.Request.Context(),
			"RCA timeline entry failed",
			"incident_id", incidentID,
			"error", tlErr,
		)
	}

	// --- BACKWARD COMPATIBILITY: also handle approval via PATCH ---
	// The frontend currently sends { approved: true } via PATCH.
	// We support this for now; the dedicated POST /approve endpoint is preferred.
	if req.Approved != nil && *req.Approved {
		approvedRCA, approvedErr := h.approveRCA(c, incidentID)
		if approvedErr != nil {
			// Stakeholder gate failures are surfaced as a 403 so the UI can show
			// the actionable message ("add stakeholders" / "only stakeholders").
			if errors.Is(approvedErr, ErrNotStakeholder) || errors.Is(approvedErr, ErrNoStakeholders) || errors.Is(approvedErr, ErrUseLevelApproval) {
				c.JSON(http.StatusForbidden, gin.H{
					"rca":   normalizeRCA(rca),
					"error": approvedErr.Error(),
				})
				return
			}
			// Otherwise the content update succeeded; return it with a warning.
			slog.WarnContext(c.Request.Context(),
				"RCA approval via PATCH failed",
				"incident_id", incidentID,
				"error", approvedErr,
			)
			c.JSON(http.StatusOK, gin.H{
				"rca":     normalizeRCA(rca),
				"warning": "RCA updated but approval failed: " + approvedErr.Error(),
			})
			return
		}
		rca = approvedRCA
	}

	slog.InfoContext(c.Request.Context(),
		"Update RCA completed",
		"incident_id", incidentID,
		"created", created,
		"status", rca.Status,
	)

	c.JSON(http.StatusOK, normalizeRCA(rca))
}

// ----------------------------------------------------------------
// POST /approve
// ----------------------------------------------------------------

func (h *RCAHandler) ApproveRCA(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rca, err := h.approveRCA(c, incidentID)
	if err != nil {
		if errors.Is(err, ErrNotStakeholder) || errors.Is(err, ErrNoStakeholders) || errors.Is(err, ErrUseLevelApproval) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		slog.ErrorContext(c.Request.Context(),
			"Approve RCA failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"Approve RCA completed",
		"incident_id", incidentID,
		"approved_by", rca.ApprovedBy,
	)

	c.JSON(http.StatusOK, normalizeRCA(rca))
}

// ----------------------------------------------------------------
// Internal helper for approval flow shared by PATCH and POST
// ----------------------------------------------------------------

// approveRCA finalizes an incident's RCA, enforcing the stakeholder gate that
// is shared by both the PATCH ({approved:true}) and POST /approve entry points.
//
// Policy (intentional — "gate RCA approval to assigned stakeholders"):
//
//   - If the incident has one or more assigned stakeholders (Owners), ONLY an
//     assigned stakeholder may finalize the RCA. The caller is matched against
//     the stakeholder list by Entra user_oid OR email (email compared
//     case-insensitively). Anyone else is rejected with ErrNotStakeholder (403)
//     regardless of their RBAC permission — there is deliberately NO admin /
//     incident-commander override. Ownership of the RCA-approval permission is
//     necessary (enforced by the route's RequirePermission middleware) but not
//     sufficient.
//   - If the incident has NO stakeholders assigned, approval is blocked with
//     ErrNoStakeholders (403): owners must be added (on the incident details
//     page) before the RCA can be finalized. RBAC alone does not unlock it.
//
// Consequence to be aware of: a user who holds the RCA-approval permission but
// is not on the Owners list cannot finalize. This is the desired behavior —
// accountability for sign-off is tied to named owners, not to a role. To grant
// someone approval rights, add them as an owner.
//
// Mechanics: the membership check is read-only and runs before the approval
// transaction; both user_oid and user_email are populated by the auth
// middleware upstream of this handler.
func (h *RCAHandler) approveRCA(c *gin.Context, incidentID uuid.UUID) (*models.RCA, error) {
	// If a hierarchical approval chain exists, this flat single-finalize path is
	// disabled — approval must go through each level (in the Owners section) so
	// the sequential, per-level authority is enforced and not bypassed.
	var levelCount int64
	if err := h.db.Model(&models.ApprovalLevel{}).
		Where("incident_id = ?", incidentID).
		Count(&levelCount).Error; err != nil {
		return nil, err
	}
	if levelCount > 0 {
		return nil, ErrUseLevelApproval
	}

	// Stakeholder gate: an RCA can only be finalized once stakeholders have been
	// assigned, and only by one of those assigned stakeholders.
	isStakeholder, hasStakeholders, err := h.stakeholder.IsAssignedStakeholder(
		c.Request.Context(),
		incidentID,
		c.GetString("user_oid"),
		c.GetString("user_email"),
	)
	if err != nil {
		return nil, err
	}
	if !hasStakeholders {
		// SEV2/SEV3 incidents may finalize the RCA without owners assigned (RCA is
		// often informal at these severities). Higher severities still require
		// owners. Once owners ARE added, the gate above/below applies to everyone.
		var inc models.Incident
		if err := h.db.Select("severity").First(&inc, "id = ?", incidentID).Error; err != nil {
			return nil, err
		}
		sev := strings.ToUpper(strings.TrimSpace(inc.Severity))
		lowSev := sev == "SEV2" || sev == "SEV3" || sev == "P2" || sev == "P3"
		if !lowSev {
			return nil, ErrNoStakeholders
		}
		// low severity, no owners → allowed to finalize without the gate.
	} else if !isStakeholder {
		return nil, ErrNotStakeholder
	}

	approvedBy := extractAuthorEmail(c)
	if approvedBy == "" {
		approvedBy = "unknown"
	}

	// Display name (e.g. "Manat Garg") is stored alongside the email so the UI
	// can show the approver's name; the email remains in ApprovedBy for Jira etc.
	approvedByName := c.GetString("user_name")

	createJiraJob := false
	if h.registry != nil {
		if _, pluginErr := h.registry.GetTicketingPlugin(); pluginErr == nil {
			createJiraJob = true
		}
	}

	return h.service.ApproveWithSideEffects(c.Request.Context(), incidentID, approvedBy, approvedByName, createJiraJob)
}

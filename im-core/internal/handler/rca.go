package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ----------------------------------------------------------------
// RCA Handler
// ----------------------------------------------------------------

type RCAHandler struct {
	db       *gorm.DB
	service  *service.RCAService
	registry *engine.PluginRegistry
}

// NewRCAHandler creates a new RCA handler.
func NewRCAHandler(db *gorm.DB, registry *engine.PluginRegistry) *RCAHandler {
	return &RCAHandler{
		db:       db,
		service:  service.NewRCAService(db),
		registry: registry,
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
			// If approval fails, return the updated RCA but include a warning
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

func (h *RCAHandler) approveRCA(c *gin.Context, incidentID uuid.UUID) (*models.RCA, error) {
	approvedBy := extractAuthorEmail(c)
	if approvedBy == "" {
		approvedBy = "unknown"
	}

	createJiraJob := false
	if h.registry != nil {
		if _, pluginErr := h.registry.GetTicketingPlugin(); pluginErr == nil {
			createJiraJob = true
		}
	}

	return h.service.ApproveWithSideEffects(c.Request.Context(), incidentID, approvedBy, createJiraJob)
}

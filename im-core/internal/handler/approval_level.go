package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/service"
	"gorm.io/gorm"
)

// ApprovalLevelHandler exposes the hierarchical RCA approval chain: ordered
// levels, level-scoped owners, and per-level approvals.
type ApprovalLevelHandler struct {
	db       *gorm.DB
	service  *service.ApprovalLevelService
	registry *engine.PluginRegistry
}

func NewApprovalLevelHandler(db *gorm.DB, registry *engine.PluginRegistry) *ApprovalLevelHandler {
	return &ApprovalLevelHandler{
		db:       db,
		service:  service.NewApprovalLevelService(db),
		registry: registry,
	}
}

// statusForChainErr maps service errors to HTTP status codes.
func statusForChainErr(err error) int {
	switch {
	case errors.Is(err, service.ErrIncidentClosed),
		errors.Is(err, service.ErrLowerLevelsPending),
		errors.Is(err, service.ErrLevelAlreadyDone),
		errors.Is(err, service.ErrLevelNotEmpty),
		errors.Is(err, service.ErrLevelNotLast),
		errors.Is(err, service.ErrPrevLevelEmpty),
		errors.Is(err, service.ErrOwnerExists),
		errors.Is(err, service.ErrRCAEmpty),
		errors.Is(err, service.ErrLevelHasNoOwners):
		return http.StatusConflict
	case errors.Is(err, service.ErrNotLevelOwner):
		return http.StatusForbidden
	case errors.Is(err, service.ErrLevelNotFound),
		errors.Is(err, service.ErrIncidentNotFound),
		errors.Is(err, service.ErrStakeholderNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

// GET /incidents/:id/approval-chain
func (h *ApprovalLevelHandler) GetChain(c *gin.Context) {
	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	chain, err := h.service.GetChain(c.Request.Context(), incidentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chain)
}

// POST /incidents/:id/approval-levels
func (h *ApprovalLevelHandler) AddLevel(c *gin.Context) {
	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order, err := h.service.AddLevel(c.Request.Context(), incidentID, extractAuthorEmail(c))
	if err != nil {
		c.JSON(statusForChainErr(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"level": order})
}

// DELETE /incidents/:id/approval-levels/:level
func (h *ApprovalLevelHandler) RemoveLevel(c *gin.Context) {
	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	level, err := strconv.Atoi(c.Param("level"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid level"})
		return
	}
	if err := h.service.RemoveLevel(c.Request.Context(), incidentID, level); err != nil {
		c.JSON(statusForChainErr(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "level removed"})
}

type addLevelOwnersRequest struct {
	Users []struct {
		UserID      string `json:"userId" binding:"required"`
		DisplayName string `json:"displayName" binding:"required"`
		Email       string `json:"email"`
	} `json:"users" binding:"required"`
}

// POST /incidents/:id/approval-levels/:level/owners
func (h *ApprovalLevelHandler) AddOwners(c *gin.Context) {
	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	level, err := strconv.Atoi(c.Param("level"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid level"})
		return
	}
	var req addLevelOwnersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	entries := make([]service.AddStakeholderEntry, 0, len(req.Users))
	for _, u := range req.Users {
		entries = append(entries, service.AddStakeholderEntry{
			UserID:      u.UserID,
			DisplayName: u.DisplayName,
			Email:       u.Email,
		})
	}
	added, err := h.service.AddOwners(c.Request.Context(), incidentID, level, entries, extractAuthorEmail(c))
	if err != nil {
		c.JSON(statusForChainErr(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"owners": added})
}

// DELETE /incidents/:id/approval-owners/:userId
func (h *ApprovalLevelHandler) RemoveOwner(c *gin.Context) {
	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.Param("userId")
	if err := h.service.RemoveOwner(c.Request.Context(), incidentID, userID); err != nil {
		c.JSON(statusForChainErr(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "owner removed"})
}

// POST /incidents/:id/approval-levels/:level/approve
func (h *ApprovalLevelHandler) ApproveLevel(c *gin.Context) {
	incidentID, err := validateRCAIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	level, err := strconv.Atoi(c.Param("level"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid level"})
		return
	}

	outcome, err := h.service.ApproveLevel(
		c.Request.Context(),
		incidentID,
		level,
		c.GetString("user_oid"),
		c.GetString("user_email"),
		c.GetString("user_name"),
	)
	if err != nil {
		c.JSON(statusForChainErr(err), gin.H{"error": err.Error()})
		return
	}

	// Intermediate approvals post a Jira comment now (approver-only, or full
	// "Edited RCA" if the RCA was edited). The highest level posts nothing here —
	// its "Final RCA" comment is emitted when the incident is closed.
	if !outcome.IsHighest && h.hasTicketing() {
		if jobErr := h.service.CreateLevelCommentJob(c.Request.Context(), incidentID, outcome); jobErr != nil {
			// Non-fatal: the approval itself is committed.
			c.JSON(http.StatusOK, gin.H{
				"approved": true,
				"level":    outcome.Level,
				"warning":  "approval recorded but Jira comment job not enqueued: " + jobErr.Error(),
			})
			return
		}
	}

	chain, _ := h.service.GetChain(c.Request.Context(), incidentID)
	c.JSON(http.StatusOK, gin.H{
		"approved":   true,
		"level":      outcome.Level,
		"is_highest": outcome.IsHighest,
		"chain":      chain,
	})
}

func (h *ApprovalLevelHandler) hasTicketing() bool {
	if h.registry == nil {
		return false
	}
	_, err := h.registry.GetTicketingPlugin()
	return err == nil
}

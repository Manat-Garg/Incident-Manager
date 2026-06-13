package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/audit"
	"github.com/sprinklr/im-core/internal/service"
	"gorm.io/gorm"
)

type StakeholderHandler struct {
	db      *gorm.DB
	service *service.StakeholderService
}

func NewStakeholderHandler(db *gorm.DB, svc *service.StakeholderService) *StakeholderHandler {
	return &StakeholderHandler{
		db:      db,
		service: svc,
	}
}

type addStakeholdersRequest struct {
	Users []struct {
		UserID      string `json:"userId" binding:"required"`
		DisplayName string `json:"displayName" binding:"required"`
		Email       string `json:"email"`
	} `json:"users" binding:"required"`
}

func (h *StakeholderHandler) AddStakeholders(c *gin.Context) {
	id := c.Param("id")

	incidentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	var req addStakeholdersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.Users) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "users must not be empty"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	entries := make([]service.AddStakeholderEntry, len(req.Users))
	for i, u := range req.Users {
		entries[i] = service.AddStakeholderEntry{
			UserID:      u.UserID,
			DisplayName: u.DisplayName,
			Email:       u.Email,
		}
	}

	added, err := h.service.AddStakeholders(c.Request.Context(), incidentID, entries, actorOID)
	if err != nil {
		if _, ok := err.(*service.IncidentNotFoundError); ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "stakeholder handler: add failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add stakeholders"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "STAKEHOLDERS_ADDED", "incident", incidentID.String())

	c.JSON(http.StatusCreated, gin.H{"stakeholders": added})
}

func (h *StakeholderHandler) RemoveStakeholder(c *gin.Context) {
	id := c.Param("id")
	userID := c.Param("userId")

	incidentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	if err := h.service.RemoveStakeholder(c.Request.Context(), incidentID, userID); err != nil {
		if _, ok := err.(*service.StakeholderNotFoundError); ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "stakeholder not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "stakeholder handler: remove failed",
			"incident_id", incidentID,
			"user_id", userID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove stakeholder"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "STAKEHOLDER_REMOVED", "incident", incidentID.String())

	c.JSON(http.StatusOK, gin.H{"message": "stakeholder removed"})
}

func (h *StakeholderHandler) GetStakeholders(c *gin.Context) {
	id := c.Param("id")

	incidentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	stakeholders, err := h.service.GetStakeholders(c.Request.Context(), incidentID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "stakeholder handler: get failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stakeholders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stakeholders": stakeholders})
}

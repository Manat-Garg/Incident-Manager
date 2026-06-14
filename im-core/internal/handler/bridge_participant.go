package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/audit"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type BridgeParticipantHandler struct {
	db             *gorm.DB
	service        *service.BridgeParticipantService
	pluginRegistry *engine.PluginRegistry
}

func NewBridgeParticipantHandler(db *gorm.DB, svc *service.BridgeParticipantService, registry *engine.PluginRegistry) *BridgeParticipantHandler {
	return &BridgeParticipantHandler{
		db:             db,
		service:        svc,
		pluginRegistry: registry,
	}
}

type createBridgeRequest struct {
	Name         string   `json:"name" binding:"required"`
	GroupIDs     []string `json:"groupIds"`
	Participants []struct {
		ID          string `json:"id" binding:"required"`
		DisplayName string `json:"displayName" binding:"required"`
		Email       string `json:"email" binding:"required,email"`
	} `json:"participants"`
}

type addParticipantsRequest struct {
	Participants []struct {
		ID          string `json:"id" binding:"required"`
		DisplayName string `json:"displayName" binding:"required"`
		Email       string `json:"email" binding:"required,email"`
	} `json:"participants" binding:"required"`
}

type addGroupsRequest struct {
	GroupIDs []string `json:"groupIds"`
}

func (h *BridgeParticipantHandler) CreateBridge(c *gin.Context) {
	incidentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	var req createBridgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bridge name is required"})
		return
	}

	var incident models.Incident
	if err := h.db.Select("id", "title").First(&incident, "id = ?", incidentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: incident lookup failed",
			"incident_id", incidentID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load incident"})
		return
	}

	plugin, err := h.pluginRegistry.GetBridgePlugin("teams")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bridge provider plugin not configured"})
		return
	}

	bridge, err := plugin.CreateBridge(c.Request.Context(), &incident)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: plugin create failed",
			"incident_id", incidentID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create bridge"})
		return
	}

	bridge.Metadata["meeting_subject"] = name

	if err := h.db.Create(bridge).Error; err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: persist failed",
			"bridge_id", bridge.ID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to persist bridge"})
		return
	}

	directoryGroupIDs := h.splitGroupIDs(req.GroupIDs)
	if len(directoryGroupIDs) > 0 {
		if _, err := h.service.AddGroups(c.Request.Context(), bridge.ID, directoryGroupIDs); err != nil {
			slog.ErrorContext(c.Request.Context(), "bridge participant handler: create bridge group expansion failed",
				"bridge_id", bridge.ID, "error", err)
		}
	}

	if len(req.Participants) > 0 {
		entries := make([]service.ParticipantEntry, 0, len(req.Participants))
		for _, p := range req.Participants {
			entries = append(entries, service.ParticipantEntry{
				ID:          p.ID,
				DisplayName: p.DisplayName,
				Email:       p.Email,
			})
		}
		if _, err := h.service.AddParticipants(c.Request.Context(), bridge.ID, entries); err != nil {
			slog.ErrorContext(c.Request.Context(), "bridge participant handler: create bridge participant add failed",
				"bridge_id", bridge.ID, "error", err)
		}
	}

	if err := h.db.First(bridge, "id = ?", bridge.ID).Error; err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: reload failed",
			"bridge_id", bridge.ID, "error", err)
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")
	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_CREATED", "bridge", bridge.ID.String())

	c.JSON(http.StatusCreated, bridge)
}

func (h *BridgeParticipantHandler) ListBridges(c *gin.Context) {
	incidentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	var bridges []models.Bridge
	if err := h.db.Where("incident_id = ?", incidentID).Order("created_at ASC").Find(&bridges).Error; err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: list failed",
			"incident_id", incidentID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load bridges"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bridges": bridges})
}

func (h *BridgeParticipantHandler) AddParticipants(c *gin.Context) {
	bridge, err := h.loadIncidentBridge(c)
	if err != nil {
		return
	}
	bridgeID := bridge.ID

	var req addParticipantsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.Participants) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "participants must not be empty"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	entries := make([]service.ParticipantEntry, len(req.Participants))
	for i, p := range req.Participants {
		entries[i] = service.ParticipantEntry{
			ID:          p.ID,
			DisplayName: p.DisplayName,
			Email:       p.Email,
		}
	}

	result, err := h.service.AddParticipants(c.Request.Context(), bridgeID, entries)
	if err != nil {
		if errors.Is(err, service.ErrBridgeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge not found"})
			return
		}
		if errors.Is(err, service.ErrPluginNotConfigured) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bridge provider plugin not configured"})
			return
		}
		if errors.Is(err, service.ErrNoParticipants) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "participants must not be empty"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: add participants failed",
			"bridge_id", bridgeID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add participants"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_PARTICIPANTS_ADDED", "bridge", bridgeID.String())

	c.JSON(http.StatusOK, result)
}

func (h *BridgeParticipantHandler) AddGroups(c *gin.Context) {
	bridge, err := h.loadIncidentBridge(c)
	if err != nil {
		return
	}
	bridgeID := bridge.ID

	var req addGroupsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	directoryGroupIDs := h.splitGroupIDs(req.GroupIDs)
	if len(directoryGroupIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "groupIds must not be empty"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	result, err := h.service.AddGroups(c.Request.Context(), bridgeID, directoryGroupIDs)
	if err != nil {
		if errors.Is(err, service.ErrBridgeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge not found"})
			return
		}
		if errors.Is(err, service.ErrPluginNotConfigured) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bridge provider plugin not configured"})
			return
		}
		if errors.Is(err, service.ErrNoGroupIDs) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "groupIds must not be empty"})
			return
		}
		if errors.Is(err, service.ErrDirectoryNotConfigured) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "directory plugin not configured"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: add groups failed",
			"bridge_id", bridgeID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add groups"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_GROUPS_ADDED", "bridge", bridgeID.String())

	c.JSON(http.StatusOK, result)
}

func (h *BridgeParticipantHandler) GetBridgeParticipants(c *gin.Context) {
	bridge, err := h.loadIncidentBridge(c)
	if err != nil {
		return
	}
	bridgeID := bridge.ID

	plugin, err := h.pluginRegistry.GetBridgePlugin(bridge.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bridge provider plugin not configured"})
		return
	}

	participants, err := plugin.GetMeetingParticipants(c.Request.Context(), bridge)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: get participants failed",
			"bridge_id", bridgeID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get participants"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"participants": participants})
}

func (h *BridgeParticipantHandler) loadIncidentBridge(c *gin.Context) (*models.Bridge, error) {
	incidentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return nil, err
	}

	bridgeID, err := uuid.Parse(c.Param("bridgeId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bridge ID format"})
		return nil, err
	}

	var incident models.Incident
	if err := h.db.Select("id").First(&incident, "id = ?", incidentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
			return nil, err
		}
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: incident lookup failed",
			"incident_id", incidentID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load incident"})
		return nil, err
	}

	var bridge models.Bridge
	if err := h.db.First(&bridge, "id = ?", bridgeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge not found"})
			return nil, err
		}
		slog.ErrorContext(c.Request.Context(), "bridge participant handler: bridge lookup failed",
			"incident_id", incidentID, "bridge_id", bridgeID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load bridge"})
		return nil, err
	}

	if bridge.IncidentID != incident.ID {
		c.JSON(http.StatusNotFound, gin.H{"error": "bridge not found"})
		return nil, gorm.ErrRecordNotFound
	}

	return &bridge, nil
}

func (h *BridgeParticipantHandler) splitGroupIDs(groupIDs []string) []string {
	directoryGroupIDs := make([]string, 0, len(groupIDs))

	for _, id := range groupIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			continue
		}
		directoryGroupIDs = append(directoryGroupIDs, trimmed)
	}

	return directoryGroupIDs
}

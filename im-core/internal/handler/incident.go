package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type IncidentHandler struct {
	db             *gorm.DB
	wf             *config.WorkflowConfig
	pluginRegistry *engine.PluginRegistry
}

func NewIncidentHandler(db *gorm.DB, registry *engine.PluginRegistry) *IncidentHandler {
	return &IncidentHandler{
		db:             db,
		wf:             config.GetWorkflow(),
		pluginRegistry: registry,
	}
}

type createIncidentRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Severity    string `json:"severity" binding:"required"`

	Service string `json:"service" binding:"required"`

	Workflow struct {
		Name string `json:"name"`
	} `json:"workflow"`

	Customer struct {
		CustomerID *string `json:"customer_id"`
	} `json:"customer"`

	Assignment struct {
		TeamID            string `json:"team_id" binding:"required"`
		IncidentCommander string `json:"incident_commander"`
	} `json:"assignment"`

	Bridge struct {
		Provider string `json:"provider"`
		Mode     string `json:"mode"`
		BridgeID string `json:"bridge_id"`
		Name     string `json:"name"`
	} `json:"bridge"`

	ImportantURLs []string         `json:"important_urls"`
	Attachments   []map[string]any `json:"attachments"`
	Metadata      map[string]any   `json:"metadata"`
}

func generateIncidentDisplayID(db *gorm.DB) (string, error) {
	var count int64

	if err := db.Model(&models.Incident{}).Count(&count).Error; err != nil {
		return "", err
	}

	return fmt.Sprintf("INC-%06d", count+1), nil
}

func (h *IncidentHandler) Create(c *gin.Context) {
	slog := logger.GetSLogger()

	authHeader := c.GetHeader("Authorization")

	slog.InfoContext(c.Request.Context(), "Create incident request started",
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"content_length", c.Request.ContentLength,
		"authorization_present", authHeader != "",
		"authorization_length", len(authHeader),
	)

	var req createIncidentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create incident request bind failed",
			"error", err,
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	slog.InfoContext(c.Request.Context(), "Create incident request parsed",
		"title", req.Title,
		"description", req.Description,
		"severity", req.Severity,
		"service", req.Service,
		"workflow_name", req.Workflow.Name,
		"customer_id", req.Customer.CustomerID,
		"assignment_team_id", req.Assignment.TeamID,
		"assignment_incident_commander", req.Assignment.IncidentCommander,
		"bridge_provider", req.Bridge.Provider,
		"bridge_mode", req.Bridge.Mode,
		"bridge_id", req.Bridge.BridgeID,
		"bridge_name", req.Bridge.Name,
		"important_urls", req.ImportantURLs,
		"attachments", req.Attachments,
		"metadata", req.Metadata,
	)

	// ----------------------------------------------------------------
	// Metadata Construction
	// ----------------------------------------------------------------

	metadata := datatypes.JSONMap{}

	if req.Metadata != nil {
		for k, v := range req.Metadata {
			metadata[k] = v
		}
	}

	if len(req.Attachments) > 0 {
		metadata["attachments"] = req.Attachments
	}

	if len(req.ImportantURLs) > 0 {
		metadata["important_urls"] = req.ImportantURLs
	}

	if req.Bridge.Mode != "" && req.Bridge.Mode != "none" {
		metadata["bridge"] = map[string]any{
			"provider":  req.Bridge.Provider,
			"mode":      req.Bridge.Mode,
			"bridge_id": req.Bridge.BridgeID,
			"name":      req.Bridge.Name,
		}
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident metadata prepared",
		"metadata", metadata,
	)

	// ----------------------------------------------------------------
	// Display ID
	// ----------------------------------------------------------------

	displayID, err := generateIncidentDisplayID(h.db)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create incident display ID generation failed",
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate incident display id",
		})

		return
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident display ID generated",
		"display_id", displayID,
	)

	// ----------------------------------------------------------------
	// Incident Model
	// ----------------------------------------------------------------

	incident := &models.Incident{
		ID:           uuid.New(),
		Title:        req.Title,
		Description:  req.Description,
		DisplayID:    displayID,
		Severity:     req.Severity,
		Service:      req.Service,
		Team:         req.Assignment.TeamID,
		CustomerID:   req.Customer.CustomerID,
		WorkflowName: h.wf.Name,
		CurrentState: h.wf.InitialState,
		Metadata:     metadata,
		CreatedBy:    uuid.New(),
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident model prepared",
		"incident_id", incident.ID,
		"display_id", incident.DisplayID,
	)

	// ----------------------------------------------------------------
	// Transaction Start
	// ----------------------------------------------------------------

	tx := h.db.Begin()

	if tx.Error != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create incident transaction begin failed",
			"error", tx.Error,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to begin transaction",
		})

		return
	}

	// ----------------------------------------------------------------
	// Create Incident
	// ----------------------------------------------------------------

	if err := tx.Create(incident).Error; err != nil {

		tx.Rollback()

		slog.ErrorContext(c.Request.Context(),
			"Create incident database insert failed",
			"incident_id", incident.ID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident database insert completed",
		"incident_id", incident.ID,
	)

	// ----------------------------------------------------------------
	// Create Ticket Job
	// ----------------------------------------------------------------

	ticketJob := models.IntegrationJob{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Type:       "ticket.create",
		Provider:   "jira",
		Status:     models.JobPending,
	}

	if err := tx.Create(&ticketJob).Error; err != nil {

		tx.Rollback()

		slog.ErrorContext(c.Request.Context(),
			"Create incident ticket job creation failed",
			"incident_id", incident.ID,
			"job_id", ticketJob.ID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create ticket job",
		})

		return
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident ticket job created",
		"incident_id", incident.ID,
		"job_id", ticketJob.ID,
	)

	// ----------------------------------------------------------------
	// Create Bridge Job
	// ----------------------------------------------------------------

	var bridgeJob *models.IntegrationJob

	if req.Bridge.Mode == "create" {

		if req.Bridge.Provider == "" {
			req.Bridge.Provider = "teams"
		}

		bridgeJobModel := models.IntegrationJob{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Type:       "bridge.create",
			Provider:   req.Bridge.Provider,
			Status:     models.JobPending,
		}

		if err := tx.Create(&bridgeJobModel).Error; err != nil {

			tx.Rollback()

			slog.ErrorContext(c.Request.Context(),
				"Create incident bridge job creation failed",
				"incident_id", incident.ID,
				"job_id", bridgeJobModel.ID,
				"error", err,
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create bridge job",
			})

			return
		}

		bridgeJob = &bridgeJobModel

		slog.InfoContext(c.Request.Context(),
			"Create incident bridge job created",
			"incident_id", incident.ID,
			"job_id", bridgeJob.ID,
			"provider", bridgeJob.Provider,
		)

	} else {

		slog.InfoContext(c.Request.Context(),
			"Create incident bridge job skipped",
			"incident_id", incident.ID,
			"bridge_mode", req.Bridge.Mode,
		)
	}

	// ----------------------------------------------------------------
	// Commit Transaction
	// ----------------------------------------------------------------

	if err := tx.Commit().Error; err != nil {

		slog.ErrorContext(c.Request.Context(),
			"Create incident transaction commit failed",
			"incident_id", incident.ID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to commit transaction",
		})

		return
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident transaction committed",
		"incident_id", incident.ID,
	)

	// ----------------------------------------------------------------
	// Response
	// ----------------------------------------------------------------

	response := gin.H{
		"id":               incident.ID,
		"display_id":       incident.DisplayID,
		"title":            incident.Title,
		"description":      incident.Description,
		"severity":         incident.Severity,
		"service":          incident.Service,
		"team":             incident.Team,
		"customer_id":      incident.CustomerID,
		"workflow_name":    incident.WorkflowName,
		"current_state":    incident.CurrentState,
		"metadata":         incident.Metadata,
		"created_by":       incident.CreatedBy,
		"ticket_status":    "pending",
		"ticket_job_id":    ticketJob.ID,
		"bridge_status":    nil,
		"bridge_job_id":    nil,
		"integration_mode": "async",
	}

	if bridgeJob != nil {
		response["bridge_status"] = "pending"
		response["bridge_job_id"] = bridgeJob.ID
	}

	slog.InfoContext(c.Request.Context(),
		"Create incident response prepared",
		"incident_id", incident.ID,
		"ticket_job_id", ticketJob.ID,
	)

	c.JSON(http.StatusCreated, response)

	slog.InfoContext(c.Request.Context(),
		"Create incident request completed",
		"incident_id", incident.ID,
		"status", http.StatusCreated,
	)
}

func (h *IncidentHandler) List(c *gin.Context) {
	var incidents []models.Incident

	query := h.db.Model(&models.Incident{})

	if service := c.Query("service"); service != "" {
		query = query.Where("service = ?", service)
	}
	if team := c.Query("team"); team != "" {
		query = query.Where("team = ?", team)
	}
	if severity := c.Query("severity"); severity != "" {
		query = query.Where("severity = ?", severity)
	}
	if state := c.Query("state"); state != "" {
		query = query.Where("current_state = ?", state)
	}

	if err := query.
		Order("created_at DESC").
		Find(&incidents).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"incidents": incidents})
}

func (h *IncidentHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")

	incidentID, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid incident ID",
		})
		return
	}

	var incident models.Incident
	if err := h.db.
		Preload("Tickets").
		First(&incident, "id = ?", incidentID).
		Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "incident not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, incident)
}

type addBridgeParticipantRequest struct {
	Email string `json:"email" binding:"required,email"`
	Name  string `json:"name"`
}

func (h *IncidentHandler) AddBridgeParticipant(c *gin.Context) {
	var req addBridgeParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	incidentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID"})
		return
	}

	var bridge models.Bridge
	if err := h.db.First(&bridge, "incident_id = ?", incidentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge not found for incident"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	plugin, err := h.pluginRegistry.GetBridgePlugin(bridge.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bridge provider plugin not configured"})
		return
	}

	newMetadata, err := plugin.AddParticipant(
		c.Request.Context(),
		&bridge,
		req.Email,
		req.Name,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// ✅ Handler owns mutation + persistence
	bridge.Metadata = newMetadata

	if err := h.db.Save(&bridge).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bridge)
}

// GetBridge retrieves the bridge for a specific incident
func (h *IncidentHandler) GetBridge(c *gin.Context) {
	idParam := c.Param("id")

	incidentID, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid incident ID",
		})
		return
	}

	var bridge models.Bridge
	if err := h.db.
		First(&bridge, "incident_id = ?", incidentID).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "bridge not found for incident",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, bridge)
}

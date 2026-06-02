package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/internal/audit"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/models"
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

	Bridges []struct {
		Provider string `json:"provider"`
		Mode     string `json:"mode"`
		BridgeID string `json:"bridge_id"`
		Name     string `json:"name"`
	} `json:"bridges"`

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
		"bridges_count", len(req.Bridges),
		"bridges", req.Bridges,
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

	if len(req.Bridges) > 0 {
		var bridges []map[string]any

		for _, b := range req.Bridges {
			if b.Mode == "" || b.Mode == "none" {
				continue
			}

			bridges = append(bridges, map[string]any{
				"provider":  b.Provider,
				"mode":      b.Mode,
				"bridge_id": b.BridgeID,
				"name":      b.Name,
			})
		}

		if len(bridges) > 0 {
			metadata["bridges"] = bridges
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

	//(STATE TIMINGS)

	if incident.StateTimings == nil {
		incident.StateTimings = datatypes.JSONMap{}
	}

	incident.StateTimings[incident.CurrentState] = time.Now().UTC()

	if err := tx.Save(incident).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to save state timings",
		})
		return
	}

	//(TIMELINE)

	timeline := models.TimelineEntry{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Type:       "create",
		Message:    "Incident created",
		CreatedAt:  time.Now(),
	}

	if err := tx.Create(&timeline).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create timeline entry",
		})
		return
	}

	//(ATTACHMENTS TABLE)

	for _, att := range req.Attachments {

		attachment := models.Attachment{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Name:       fmt.Sprintf("%v", att["name"]),
			URL:        fmt.Sprintf("%v", att["url"]),
			CreatedAt:  time.Now(),
		}

		if err := tx.Create(&attachment).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to save attachments",
			})
			return
		}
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

	for _, b := range req.Bridges {

		if b.Mode != "create" {
			continue
		}

		provider := b.Provider
		if provider == "" {
			provider = "teams"
		}

		bridgeJobModel := models.IntegrationJob{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Type:       "bridge.create",
			Provider:   provider,
			Status:     models.JobPending,
		}

		if err := tx.Create(&bridgeJobModel).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create bridge job",
			})
			return
		}
		bridgeJob = &bridgeJobModel
		slog.Info(
			"Create incident bridge job created",
			"incident_id", incident.ID,
			"job_id", bridgeJobModel.ID,
			"provider", provider,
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

	// - NEW: audit log (NO role, NO permission, timestamp inside helper)
	audit.Log(
		h.db,
		c.GetString("user_oid"),
		c.GetString("user_email"),
		"INCIDENT_CREATED",
		"incident",
		incident.ID.String(),
	)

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

func (h *IncidentHandler) Update(c *gin.Context) {

	id := c.Param("id")

	// - VALIDATE: parse UUID first to avoid panic
	incidentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	var patch map[string]interface{}
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// - ALLOWLIST: only these fields can be patched
	allowedFields := map[string]bool{
		"title":       true,
		"description": true,
		"severity":    true,
		"metadata":    true,
		"attachments": true,
	}

	// Filter patch to allowlisted fields only
	filteredPatch := make(map[string]interface{})
	for k, v := range patch {
		if allowedFields[k] {
			filteredPatch[k] = v
		}
	}

	// - START TRANSACTION for attachment operations
	tx := h.db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	// HANDLE ATTACHMENTS FIRST (within transaction)
	if attachments, ok := filteredPatch["attachments"]; ok {
		// Delete old attachments
		if err := tx.Where("incident_id = ?", incidentID).Delete(&models.Attachment{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete old attachments"})
			return
		}

		// Create new attachments
		if arr, ok := attachments.([]interface{}); ok {
			for _, a := range arr {
				if attMap, ok := a.(map[string]interface{}); ok {
					newAtt := models.Attachment{
						ID:         uuid.New(),
						IncidentID: incidentID,
						Name:       fmt.Sprintf("%v", attMap["name"]),
						URL:        fmt.Sprintf("%v", attMap["url"]),
						CreatedAt:  time.Now(),
					}

					if err := tx.Create(&newAtt).Error; err != nil {
						tx.Rollback()
						c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create attachment"})
						return
					}
				}
			}
		}

		delete(filteredPatch, "attachments") // MUST be BEFORE Updates()
	}

	// Perform update with allowlisted fields only
	if err := tx.Model(&models.Incident{}).
		Where("id = ?", incidentID).
		Updates(filteredPatch).Error; err != nil {

		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	// Fetch updated incident (ADD ATTACHMENTS PRELOAD)
	var updated models.Incident
	if err := h.db.Preload("Tickets").
		Preload("Attachments").
		First(&updated, "id = ?", incidentID).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch updated incident",
		})
		return
	}

	// TIMELINE ENTRY
	timeline := models.TimelineEntry{
		ID:         uuid.New(),
		IncidentID: updated.ID,
		Type:       "update",
		Message:    "Incident updated",
		CreatedAt:  time.Now(),
	}

	if err := h.db.Create(&timeline).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create timeline entry",
		})
		return
	}

	// - FIX: Deduplicate job creation logic (both title and description now create a single job)
	hasTitle := false
	hasDescription := false
	if _, ok := filteredPatch["title"]; ok {
		hasTitle = true
	}
	if _, ok := filteredPatch["description"]; ok {
		hasDescription = true
	}

	if hasTitle || hasDescription {
		updateJob := models.IntegrationJob{
			ID:         uuid.New(),
			IncidentID: updated.ID,
			Type:       "ticket.update",
			Provider:   "jira",
			Status:     models.JobPending,
		}

		if err := h.db.Create(&updateJob).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create update job",
			})
			return
		}
	}

	audit.Log(
		h.db,
		c.GetString("user_oid"),
		c.GetString("user_email"),
		"INCIDENT_UPDATED",
		"incident",
		updated.ID.String(),
	)

	c.JSON(http.StatusOK, updated)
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

	// - Handler owns mutation + persistence
	bridge.Metadata = newMetadata

	if err := h.db.Save(&bridge).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bridge)
}

func (h *IncidentHandler) isValidTransition(from, to string) bool {

	for _, t := range h.wf.Transitions {
		if t.From == from && t.To == to {
			return true
		}
	}

	return false
}

func (h *IncidentHandler) validateRules(
	ctx context.Context,
	incident models.Incident,
	from, to string,
) error {
	// - SAFETY: guard against nil workflow config
	if h.wf == nil {
		return fmt.Errorf("workflow config not initialized")
	}

	for _, t := range h.wf.Transitions {
		if t.From == from && t.To == to {

			for _, rule := range t.Rules {

				switch rule.Type {

				case "rca_approved":
					// example: check metadata flag
					if incident.Metadata["rca_approved"] != true {
						return fmt.Errorf("RCA must be approved before closing")
					}

				case "stakeholder_assigned":
					if incident.CustomerID == nil {
						return fmt.Errorf("stakeholder must be assigned")
					}

				case "plugin":
					if rule.Name == "" {
						return fmt.Errorf("governance rule name is required")
					}

					pluginRule, err := h.pluginRegistry.GetGovernanceRule(rule.Name)
					if err != nil {
						return err
					}

					passed, reason, err := pluginRule.Check(context.Background(), &incident)
					if err != nil {
						return err
					}
					if !passed {
						if reason == "" {
							reason = "governance rule failed"
						}
						return fmt.Errorf("%s", reason)
					}
				}
			}
		}
	}

	return nil
}

/* func (h *IncidentHandler) applyTiming(
	incident *models.Incident,
	from, to string,
) {

	now := time.Now().UTC().Format(time.RFC3339)

	for _, t := range h.wf.Transitions {
		if t.From == from && t.To == to && t.TimingKey != "" {

			if incident.Metadata == nil {
				incident.Metadata = datatypes.JSONMap{}
			}

			incident.Metadata[t.TimingKey] = now
		}
	}
} */

type transitionRequest struct {
	To string `json:"to" binding:"required"`
}

func (h *IncidentHandler) Transition(c *gin.Context) {

	id := c.Param("id")

	incidentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	var req transitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// - Fetch incident
	var incident models.Incident
	if err := h.db.Preload("Tickets").First(&incident, "id = ?", incidentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return
	}

	from := incident.CurrentState
	to := req.To

	// - Validate transition
	if !h.isValidTransition(from, to) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("invalid transition: %s → %s", from, to),
		})
		return
	}

	// - Rule validation
	if err := h.validateRules(c.Request.Context(), incident, from, to); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// - - - REPLACE applyTiming WITH THIS
	if incident.StateTimings == nil {
		incident.StateTimings = datatypes.JSONMap{}
	}
	incident.StateTimings[to] = time.Now().UTC()

	// - Update state
	incident.CurrentState = to

	if err := h.db.Save(&incident).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// - - - ADD TIMELINE ENTRY
	timeline := models.TimelineEntry{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Type:       "state_change",
		Message:    fmt.Sprintf("Moved from %s to %s", from, to),
		Metadata: datatypes.JSONMap{
			"from": from,
			"to":   to,
		},
		CreatedAt: time.Now(),
	}

	if err := h.db.Create(&timeline).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create timeline entry",
		})
		return
	}

	// - Create async Jira job
	transitionJob := models.IntegrationJob{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Type:       "ticket.transition",
		Provider:   "jira",
		Status:     models.JobPending,
		Metadata: datatypes.JSONMap{
			"from": from,
			"to":   to,
		},
	}

	if err := h.db.Create(&transitionJob).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create transition job",
		})
		return
	}

	// - Audit
	audit.Log(
		h.db,
		c.GetString("user_oid"),
		c.GetString("user_email"),
		"INCIDENT_TRANSITIONED",
		"incident",
		incident.ID.String(),
	)

	c.JSON(http.StatusOK, incident)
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

func (h *IncidentHandler) GetTimeline(c *gin.Context) {
	id := c.Param("id")

	incidentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	var timeline []models.TimelineEntry

	if err := h.db.
		Where("incident_id = ?", incidentID).
		Order("created_at DESC").
		Find(&timeline).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"timeline": timeline})
}

func (h *IncidentHandler) DownloadAttachment(c *gin.Context) {
	id := c.Param("id")

	attachmentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment ID format"})
		return
	}

	var att models.Attachment
	if err := h.db.First(&att, "id = ?", attachmentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "attachment not found"})
		return
	}

	if att.Path != "" {
		// - SECURITY: Validate path to prevent path traversal attacks
		cleanPath := filepath.Clean(att.Path)

		// Resolve allowed attachments directory to an absolute path. Do not rely on
		// a relative fallback because the process working directory can vary at runtime.
		allowedDirEnv := os.Getenv("ATTACHMENTS_DIR")
		allowedDir, err := filepath.Abs(allowedDirEnv)
		if err != nil || allowedDirEnv == "" {
			// Fall back to an absolute path under current working directory.
			allowedDir, _ = filepath.Abs("attachments")
		}
		allowedDir = filepath.Clean(allowedDir)

		// Resolve the requested file path to an absolute path as well so containment
		// checks are reliable regardless of whether the stored path was absolute.
		pathAbs, err := filepath.Abs(cleanPath)
		if err != nil {
			slog.Error("failed to resolve attachment path", "path", cleanPath, "err", err)
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}

		// Ensure the file is within the allowed directory using relative path validation.
		rel, err := filepath.Rel(allowedDir, pathAbs)
		if err != nil || strings.HasPrefix(rel, "..") {
			slog.Error("path traversal attempt detected",
				"requested_path", att.Path,
				"clean_path", cleanPath,
				"allowed_dir", allowedDir,
				"relative", rel,
			)
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		// Verify the file exists and is readable
		if _, err := os.Stat(pathAbs); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}

		c.File(pathAbs)
		return
	}

	if att.URL != "" {
		c.Redirect(http.StatusFound, att.URL)
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment"})
}

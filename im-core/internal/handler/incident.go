package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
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

	//(event hooks)
	onIncidentCreated func(*models.Incident)
	onIncidentUpdated func(uuid.UUID)
	onStateChange     func(uuid.UUID, string, string, string)
}

func NewIncidentHandler(db *gorm.DB, registry *engine.PluginRegistry) *IncidentHandler {
	return &IncidentHandler{
		db:             db,
		wf:             config.GetWorkflow(),
		pluginRegistry: registry,
	}
}

func (h *IncidentHandler) SetOnIncidentCreatedHook(fn func(*models.Incident)) {
	h.onIncidentCreated = fn
}

func (h *IncidentHandler) SetOnIncidentUpdatedHook(fn func(uuid.UUID)) {
	h.onIncidentUpdated = fn
}

func (h *IncidentHandler) SetOnStateChangeHook(fn func(uuid.UUID, string, string, string)) {
	h.onStateChange = fn
}

// ----------------------------------------------------------------
// Shared helpers
// ----------------------------------------------------------------

func generateIncidentDisplayID(db *gorm.DB) (string, error) {
	// Derive the next ID from the highest existing INC-###### number rather than
	// the row count: COUNT(*) desyncs from the real sequence as soon as any
	// incident is deleted, producing IDs that collide with the unique constraint
	// idx_incidents_display_id. MAX(suffix)+1 is gap-safe.
	var maxNum int64

	if err := db.Model(&models.Incident{}).
		Where("display_id ~ '^INC-[0-9]+$'").
		Select("COALESCE(MAX(CAST(SUBSTRING(display_id FROM 5) AS INTEGER)), 0)").
		Scan(&maxNum).Error; err != nil {
		return "", err
	}

	return fmt.Sprintf("INC-%06d", maxNum+1), nil
}

// backfillImportantURLs populates ImportantURLs from metadata when DB records are absent.
// This ensures backward compatibility during the migration period.
func backfillImportantURLs(incident *models.Incident) {
	if len(incident.ImportantURLs) > 0 {
		return
	}
	if incident.Metadata == nil {
		return
	}
	if urls, ok := incident.Metadata["important_urls"]; ok {
		if urlSlice, ok := urls.([]interface{}); ok {
			for _, u := range urlSlice {
				// Handle legacy string format
				if urlStr, ok := u.(string); ok {
					incident.ImportantURLs = append(incident.ImportantURLs, models.ImportantURL{
						ID:         uuid.Nil,
						IncidentID: incident.ID,
						URL:        urlStr,
					})
					continue
				}
				// Handle new object format {title, url}
				if urlMap, ok := u.(map[string]interface{}); ok {
					urlStr, _ := urlMap["url"].(string)
					title, _ := urlMap["title"].(string)
					if urlStr == "" {
						continue
					}
					incident.ImportantURLs = append(incident.ImportantURLs, models.ImportantURL{
						ID:         uuid.Nil,
						IncidentID: incident.ID,
						Title:      title,
						URL:        urlStr,
					})
				}
			}
		}
	}
}

var extendedDetailMetadataKeys = map[string]bool{
	"additional_notes":      true,
	"assignee":              true,
	"assignee_email":        true,
	"attachments":           true,
	"causes":                true,
	"components":            true,
	"customers":             true,
	"functional_solutions":  true,
	"impacted_environments": true,
	"regions":               true,
	"source_of_requests":    true,
	"mttd":                  true,
}

func copyJSONMap(source datatypes.JSONMap) datatypes.JSONMap {
	result := datatypes.JSONMap{}
	for key, value := range source {
		result[key] = value
	}
	return result
}

func mapValue(value any) map[string]any {
	if value == nil {
		return nil
	}
	if result, ok := value.(map[string]any); ok {
		return result
	}
	if result, ok := value.(datatypes.JSONMap); ok {
		converted := map[string]any{}
		for key, val := range result {
			converted[key] = val
		}
		return converted
	}
	return nil
}

func mergeIncidentMetadata(existing datatypes.JSONMap, patch map[string]any) datatypes.JSONMap {
	result := copyJSONMap(existing)

	extendedDetails := mapValue(result["extended_details"])
	if extendedDetails == nil {
		extendedDetails = map[string]any{}
	}

	for key, value := range patch {
		if key == "extended_details" {
			for nestedKey, nestedValue := range mapValue(value) {
				extendedDetails[nestedKey] = nestedValue
			}
			continue
		}

		if extendedDetailMetadataKeys[key] {
			extendedDetails[key] = value
			continue
		}

		result[key] = value
	}

	if len(extendedDetails) > 0 {
		result["extended_details"] = extendedDetails
	}

	return result
}

func normalizeIntegrationJobs(jobs []models.IntegrationJob) []gin.H {
	result := make([]gin.H, 0, len(jobs))
	for _, job := range jobs {
		result = append(result, gin.H{
			"id":            job.ID,
			"incident_id":   job.IncidentID,
			"type":          job.Type,
			"provider":      job.Provider,
			"status":        job.Status,
			"attempts":      job.Attempts,
			"last_error":    job.LastError,
			"next_retry_at": job.NextRetry,
			"metadata":      job.Metadata,
			"created_at":    job.CreatedAt,
			"updated_at":    job.UpdatedAt,
		})
	}
	return result
}

func normalizeBridges(bridges []models.Bridge) []gin.H {
	result := make([]gin.H, 0, len(bridges))
	for _, bridge := range bridges {
		title := "Bridge Meeting"
		if value, ok := bridge.Metadata["meeting_subject"].(string); ok && value != "" {
			title = value
		}
		result = append(result, gin.H{
			"id":          bridge.ID,
			"provider":    bridge.Provider,
			"external_id": bridge.ExternalID,
			"title":       title,
			"url":         bridge.URL,
			"purpose":     "Incident coordination",
			"active":      true,
			"started_at":  bridge.CreatedAt,
			"metadata":    bridge.Metadata,
		})
	}
	return result
}

func (h *IncidentHandler) isTerminalState(state string) bool {
	if h.wf == nil {
		return false
	}
	for _, workflowState := range h.wf.States {
		if workflowState.Name == state {
			return workflowState.IsTerminal
		}
	}
	return false
}

func (h *IncidentHandler) enqueueNotificationJob(
	tx *gorm.DB,
	incidentID uuid.UUID,
	jobType string,
	metadata datatypes.JSONMap,
) (*models.IntegrationJob, error) {
	if h.pluginRegistry == nil {
		return nil, nil
	}

	notifier, err := h.pluginRegistry.GetNotifierPlugin()
	if err != nil {
		return nil, nil
	}

	provider := notifier.Name()
	if provider == "" {
		return nil, nil
	}

	job := models.IntegrationJob{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Type:       jobType,
		Provider:   provider,
		Status:     models.JobPending,
		Metadata:   metadata,
	}

	if err := tx.Create(&job).Error; err != nil {
		return nil, err
	}

	return &job, nil
}

// ----------------------------------------------------------------
// DTOs
// ----------------------------------------------------------------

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

	Bridges []bridgeRequest `json:"bridges"`
	Bridge  *bridgeRequest  `json:"bridge"`

	ImportantURLs   []map[string]string `json:"important_urls"`
	Attachments     []map[string]any    `json:"attachments"`
	Metadata        map[string]any      `json:"metadata"`
	ExtendedDetails map[string]any      `json:"extended_details"`
	TimeToDetect    string              `json:"time_to_detect"`
}

type transitionRequest struct {
	To string `json:"to" binding:"required"`
}

type addBridgeParticipantRequest struct {
	Email string `json:"email" binding:"required,email"`
	Name  string `json:"name"`
}

type bridgeRequest struct {
	Provider string `json:"provider"`
	Mode     string `json:"mode"`
	BridgeID string `json:"bridge_id"`
	Name     string `json:"name"`
}

func (req createIncidentRequest) requestedBridges() []bridgeRequest {
	bridges := make([]bridgeRequest, 0, len(req.Bridges)+1)
	bridges = append(bridges, req.Bridges...)
	if req.Bridge != nil {
		bridges = append(bridges, *req.Bridge)
	}
	return bridges
}

// ----------------------------------------------------------------
// CREATE
// ----------------------------------------------------------------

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

	bridgeRequests := req.requestedBridges()

	slog.InfoContext(c.Request.Context(), "Create incident request parsed",
		"title", req.Title,
		"description", req.Description,
		"severity", req.Severity,
		"service", req.Service,
		"workflow_name", req.Workflow.Name,
		"customer_id", req.Customer.CustomerID,
		"assignment_team_id", req.Assignment.TeamID,
		"assignment_incident_commander", req.Assignment.IncidentCommander,
		"bridges_count", len(bridgeRequests),
		"bridges", bridgeRequests,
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

	if len(req.ExtendedDetails) > 0 {
		metadata["extended_details"] = req.ExtendedDetails
	}

	if req.TimeToDetect != "" {
		metadata["time_to_detect"] = req.TimeToDetect
	}

	if len(bridgeRequests) > 0 {
		var bridges []map[string]any

		for _, b := range bridgeRequests {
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
	// Persist Important URLs (dedicated table + metadata for compatibility)
	// ----------------------------------------------------------------

	for _, urlEntry := range req.ImportantURLs {
		urlStr := urlEntry["url"]
		title := urlEntry["title"]
		if urlStr == "" {
			continue
		}
		importantURL := models.ImportantURL{
			ID:         uuid.New(),
			IncidentID: incident.ID,
			Title:      title,
			URL:        urlStr,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		if err := tx.Create(&importantURL).Error; err != nil {
			tx.Rollback()
			slog.ErrorContext(c.Request.Context(),
				"Create incident important URL persistence failed",
				"incident_id", incident.ID,
				"error", err,
			)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to save important urls",
			})
			return
		}
	}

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

	now := time.Now().UTC()
	incident.StateTimings[incident.CurrentState] = now

	// Persist to dedicated StateTiming table
	stateTiming := models.StateTiming{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		State:      incident.CurrentState,
		EnteredAt:  now,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := tx.Create(&stateTiming).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Create incident state timing persistence failed",
			"incident_id", incident.ID,
			"state", incident.CurrentState,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to save state timing",
		})
		return
	}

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

	for _, b := range bridgeRequests {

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
	// Create Notification Job
	// ----------------------------------------------------------------

	notificationJob, err := h.enqueueNotificationJob(
		tx,
		incident.ID,
		"notification.trigger",
		datatypes.JSONMap{
			"event": "incident.created",
		},
	)
	if err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Create incident notification job creation failed",
			"incident_id", incident.ID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create notification job",
		})
		return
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
	if h.onIncidentCreated != nil {
		h.onIncidentCreated(incident)
	}
	// ----------------------------------------------------------------
	// Response
	// ----------------------------------------------------------------

	response := gin.H{
		"id":                  incident.ID,
		"display_id":          incident.DisplayID,
		"title":               incident.Title,
		"description":         incident.Description,
		"severity":            incident.Severity,
		"service":             incident.Service,
		"team":                incident.Team,
		"customer_id":         incident.CustomerID,
		"workflow_name":       incident.WorkflowName,
		"current_state":       incident.CurrentState,
		"metadata":            incident.Metadata,
		"created_by":          incident.CreatedBy,
		"ticket_status":       "pending",
		"ticket_job_id":       ticketJob.ID,
		"bridge_status":       nil,
		"bridge_job_id":       nil,
		"notification_status": nil,
		"notification_job_id": nil,
		"integration_mode":    "async",
	}

	if bridgeJob != nil {
		response["bridge_status"] = "pending"
		response["bridge_job_id"] = bridgeJob.ID
	}

	integrationJobs := []models.IntegrationJob{ticketJob}
	if bridgeJob != nil {
		integrationJobs = append(integrationJobs, *bridgeJob)
	}
	if notificationJob != nil {
		response["notification_status"] = "pending"
		response["notification_job_id"] = notificationJob.ID
		integrationJobs = append(integrationJobs, *notificationJob)
	}
	response["integration_jobs"] = normalizeIntegrationJobs(integrationJobs)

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

// ----------------------------------------------------------------
// UPDATE
// ----------------------------------------------------------------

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

	if importantURLs, ok := patch["importantUrls"]; ok {
		patch["important_urls"] = importantURLs
		delete(patch, "importantUrls")
	}

	// - ALLOWLIST: only these fields can be patched
	allowedFields := map[string]bool{
		"title":          true,
		"description":    true,
		"severity":       true,
		"service":        true,
		"team":           true,
		"metadata":       true,
		"attachments":    true,
		"important_urls": true,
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

	if metadataPatchRaw, ok := filteredPatch["metadata"]; ok {
		metadataPatch := mapValue(metadataPatchRaw)
		if metadataPatch == nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "metadata must be an object"})
			return
		}

		var existing models.Incident
		if err := tx.Select("metadata").First(&existing, "id = ?", incidentID).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load incident metadata"})
			return
		}

		filteredPatch["metadata"] = mergeIncidentMetadata(existing.Metadata, metadataPatch)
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

	// HANDLE IMPORTANT URLS (within transaction)
	if importantURLs, ok := filteredPatch["important_urls"]; ok {
		// Delete existing important URLs for this incident
		if err := tx.Where("incident_id = ?", incidentID).Delete(&models.ImportantURL{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete existing important urls"})
			return
		}

		// Create new important URLs
		if urlSlice, ok := importantURLs.([]interface{}); ok {
			for _, u := range urlSlice {
				var urlStr, title string
				if urlMap, ok := u.(map[string]interface{}); ok {
					urlStr, _ = urlMap["url"].(string)
					title, _ = urlMap["title"].(string)
				} else if s, ok := u.(string); ok {
					urlStr = s
				}
				if urlStr == "" {
					continue
				}
				importantURL := models.ImportantURL{
					ID:         uuid.New(),
					IncidentID: incidentID,
					Title:      title,
					URL:        urlStr,
					CreatedAt:  time.Now(),
					UpdatedAt:  time.Now(),
				}

				if err := tx.Create(&importantURL).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save important url"})
					return
				}
			}
		}

		delete(filteredPatch, "important_urls") // MUST be BEFORE Updates()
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
		Preload("Bridges").
		Preload("IntegrationJobs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Attachments").
		Preload("ImportantURLs").
		Preload("StateTimingRecords").
		Preload("Notes", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("ActionItems", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("Bridges").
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

	shouldSyncTicket := false
	for _, key := range []string{"title", "description", "severity", "service", "team", "metadata"} {
		if _, ok := filteredPatch[key]; ok {
			shouldSyncTicket = true
			break
		}
	}

	if shouldSyncTicket {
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

	backfillImportantURLs(&updated)

	if h.onIncidentUpdated != nil {
		h.onIncidentUpdated(updated.ID)
	}

	c.JSON(http.StatusOK, updated)
}

// ----------------------------------------------------------------
// LIST
// ----------------------------------------------------------------

func (h *IncidentHandler) List(c *gin.Context) {
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 {
			if parsed > 100 {
				parsed = 100
			}
			pageSize = parsed
		}
	}

	baseQuery := h.db.Model(&models.Incident{})

	if service := c.Query("service"); service != "" {
		baseQuery = baseQuery.Where("service = ?", service)
	}
	if team := c.Query("team"); team != "" {
		baseQuery = baseQuery.Where("team = ?", team)
	}
	if severity := c.Query("severity"); severity != "" {
		baseQuery = baseQuery.Where("severity = ?", severity)
	}
	if state := c.Query("state"); state != "" {
		// state may be a comma-separated list of raw states (e.g. "investigating,mitigating")
		rawStates := strings.Split(state, ",")
		baseQuery = baseQuery.Where("current_state IN ?", rawStates)
	}
	var searchOrderExpr interface{} = "created_at DESC"
	if q := c.Query("q"); q != "" {
		searchTerm := "%" + q + "%"
		prefixTerm := q + "%"
		// Search title and display_id only — service/team have dedicated filter params
		// and their values (e.g. "api_reliability") would otherwise match almost every
		// incident for common substrings like "ab".
		baseQuery = baseQuery.Where(
			"title ILIKE ? OR display_id ILIKE ?",
			searchTerm, searchTerm,
		)
		// Title-prefix matches rank first, then title-contains, then display_id.
		searchOrderExpr = gorm.Expr(
			"CASE WHEN title ILIKE ? THEN 1 WHEN title ILIKE ? THEN 2 WHEN display_id ILIKE ? THEN 3 ELSE 4 END, created_at DESC",
			prefixTerm, searchTerm, searchTerm,
		)
	}

	var total int64
	if err := baseQuery.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate status counts across all filtered incidents (not just current page)
	type statusCount struct {
		State string
		Count int64
	}
	var counts []statusCount
	if err := baseQuery.Session(&gorm.Session{}).
		Select("current_state as state, COUNT(*) as count").
		Group("current_state").
		Scan(&counts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	statusCountsMap := make(map[string]int64)
	for _, sc := range counts {
		statusCountsMap[sc.State] = sc.Count
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	var incidents []models.Incident
	if err := baseQuery.
		Preload("RCA").
		Order(searchOrderExpr).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&incidents).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Build response with rca_approved derived from the RCA table
	incidentResponses := make([]gin.H, 0, len(incidents))
	for _, inc := range incidents {
		rcaApproved := false
		if inc.RCA != nil {
			rcaApproved = inc.RCA.IsApproved()
		}
		// Preserve all original incident fields for backward compatibility
		incidentResponses = append(incidentResponses, gin.H{
			"id":                   inc.ID,
			"display_id":           inc.DisplayID,
			"title":                inc.Title,
			"description":          inc.Description,
			"severity":             inc.Severity,
			"state":                inc.CurrentState,
			"workflow_name":        inc.WorkflowName,
			"service":              inc.Service,
			"team":                 inc.Team,
			"customer_id":          inc.CustomerID,
			"metadata":             inc.Metadata,
			"state_timings":        inc.StateTimings,
			"oncall_notified_at":   inc.OnCallNotifiedAt,
			"created_by":           inc.CreatedBy,
			"created_at":           inc.CreatedAt,
			"updated_at":           inc.UpdatedAt,
			"rca_approved":         rcaApproved,
			"tickets":              inc.Tickets,
			"bridges":              inc.Bridges,
			"integration_jobs":     normalizeIntegrationJobs(inc.IntegrationJobs),
			"action_items":         inc.ActionItems,
			"attachments":          inc.Attachments,
			"important_urls":       inc.ImportantURLs,
			"state_timing_records": inc.StateTimingRecords,
			"notes":                normalizeNotes(inc.Notes),
			"rca":                  inc.RCA,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"incidents":     incidentResponses,
		"page":          page,
		"page_size":     pageSize,
		"total":         total,
		"total_pages":   totalPages,
		"status_counts": statusCountsMap,
	})
}

type noteResponse struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Author    string `json:"author"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Edited    bool   `json:"edited"`
}

func normalizeNote(n models.Note) noteResponse {
	return noteResponse{
		ID:        n.ID.String(),
		Text:      n.Text,
		Author:    n.AuthorDisplayName,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: n.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		Edited:    !n.CreatedAt.Equal(n.UpdatedAt),
	}
}

func normalizeNotes(notes []models.Note) []noteResponse {
	result := make([]noteResponse, 0, len(notes))
	for _, n := range notes {
		result = append(result, normalizeNote(n))
	}
	return result
}

// ----------------------------------------------------------------
// GET BY ID
// ----------------------------------------------------------------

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
		Preload("Attachments").
		Preload("ImportantURLs").
		Preload("StateTimingRecords").
		Preload("Notes", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("ActionItems", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("Bridges").
		Preload("RCA").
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

	backfillImportantURLs(&incident)

	rcaApproved := false
	if incident.RCA != nil {
		rcaApproved = incident.RCA.IsApproved()
	}

	response := gin.H{
		"id":                   incident.ID,
		"display_id":           incident.DisplayID,
		"title":                incident.Title,
		"description":          incident.Description,
		"severity":             incident.Severity,
		"current_state":        incident.CurrentState,
		"workflow_name":        incident.WorkflowName,
		"service":              incident.Service,
		"team":                 incident.Team,
		"customer_id":          incident.CustomerID,
		"metadata":             incident.Metadata,
		"state_timings":        incident.StateTimings,
		"oncall_notified_at":   incident.OnCallNotifiedAt,
		"created_by":           incident.CreatedBy,
		"created_at":           incident.CreatedAt,
		"updated_at":           incident.UpdatedAt,
		"rca_approved":         rcaApproved,
		"tickets":              incident.Tickets,
		"bridges":              normalizeBridges(incident.Bridges),
		"integration_jobs":     normalizeIntegrationJobs(incident.IntegrationJobs),
		"attachments":          incident.Attachments,
		"important_urls":       incident.ImportantURLs,
		"state_timing_records": incident.StateTimingRecords,
		"notes":                normalizeNotes(incident.Notes),
		"action_items":         normalizeActionItemsWithDisplayID(h.db, incident.ActionItems),
	}

	c.JSON(http.StatusOK, response)
}

// ----------------------------------------------------------------
// BRIDGE
// ----------------------------------------------------------------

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

// ----------------------------------------------------------------
// TRANSITION
// ----------------------------------------------------------------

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

	// Severity-based policy: SEV2/SEV3 incidents often have no formal RCA, so
	// they may close WITHOUT RCA approval or owners — UNLESS an approval chain
	// has been configured (owners/levels added), in which case the gates apply.
	// SEV0/SEV1 always require the gates.
	sev := strings.ToUpper(strings.TrimSpace(incident.Severity))
	lowSev := sev == "SEV2" || sev == "SEV3" || sev == "P2" || sev == "P3"
	chainConfigured := len(incident.Stakeholders) > 0
	if h.db != nil && !chainConfigured {
		var levelCount int64
		h.db.Model(&models.ApprovalLevel{}).Where("incident_id = ?", incident.ID).Count(&levelCount)
		chainConfigured = levelCount > 0
	}
	gatesApply := chainConfigured || !lowSev

	for _, t := range h.wf.Transitions {
		if t.From == from && t.To == to {

			for _, rule := range t.Rules {

				// Skip close-gates for low-severity incidents with no approval
				// chain configured.
				if !gatesApply {
					continue
				}

				switch rule.Type {

				case "rca_approved":
					// Check RCA table as the source of truth.
					// If the DB is available, query the RCA record.
					// If the DB is not available (e.g., unit tests), fall back to metadata.
					rcaApproved := false
					if h.db != nil {
						var rca models.RCA
						if err := h.db.Where("incident_id = ?", incident.ID).First(&rca).Error; err == nil {
							rcaApproved = rca.IsApproved()
						}
					} else {
						// Fallback for unit tests without a real DB
						rcaApproved = incident.Metadata["rca_approved"] == true
					}
					if !rcaApproved {
						return fmt.Errorf("RCA must be approved before closing")
					}

				case "stakeholder_assigned":
					// Satisfied by either a linked customer or at least one
					// stakeholder assigned via the incident's Stakeholders section.
					if incident.CustomerID == nil && len(incident.Stakeholders) == 0 {
						return fmt.Errorf("owner must be assigned")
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
	if err := h.db.Preload("Tickets").
		Preload("ImportantURLs").
		Preload("StateTimingRecords").
		Preload("RCA").
		Preload("Stakeholders").
		Preload("Notes", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		First(&incident, "id = ?", incidentID).Error; err != nil {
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
	now := time.Now().UTC()
	incident.StateTimings[to] = now

	// Wrap all mutations in a single transaction so that incident state,
	// state timing records, timeline entries, and integration jobs are
	// updated atomically. A rollback reverts everything.
	tx := h.db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	// Close out the previous state timing
	var previousTiming models.StateTiming
	if err := tx.Where("incident_id = ? AND state = ? AND exited_at IS NULL", incident.ID, from).
		Order("entered_at DESC").
		First(&previousTiming).Error; err == nil {
		exitTime := now
		previousTiming.ExitedAt = &exitTime
		duration := exitTime.Sub(previousTiming.EnteredAt).Seconds()
		previousTiming.DurationSeconds = &duration
		previousTiming.UpdatedAt = time.Now()
		if err := tx.Save(&previousTiming).Error; err != nil {
			tx.Rollback()
			slog.ErrorContext(c.Request.Context(),
				"Transition previous state timing update failed",
				"incident_id", incident.ID,
				"state", from,
				"error", err,
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update previous state timing"})
			return
		}
	}

	// Create new state timing record
	stateTiming := models.StateTiming{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		State:      to,
		EnteredAt:  now,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := tx.Create(&stateTiming).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Transition state timing persistence failed",
			"incident_id", incident.ID,
			"state", to,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create state timing record"})
		return
	}

	// Update incident state
	incident.CurrentState = to

	if err := tx.Save(&incident).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Transition incident state update failed",
			"incident_id", incident.ID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update incident state"})
		return
	}

	// Create timeline entry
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

	if err := tx.Create(&timeline).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Transition timeline entry creation failed",
			"incident_id", incident.ID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create timeline entry"})
		return
	}

	// Create async Jira transition job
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

	if err := tx.Create(&transitionJob).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Transition integration job creation failed",
			"incident_id", incident.ID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create transition job"})
		return
	}

	if h.isTerminalState(to) {
		if _, err := h.enqueueNotificationJob(
			tx,
			incident.ID,
			"notification.resolve",
			datatypes.JSONMap{
				"event": "incident.terminal",
				"from":  from,
				"to":    to,
			},
		); err != nil {
			tx.Rollback()
			slog.ErrorContext(c.Request.Context(),
				"Transition notification job creation failed",
				"incident_id", incident.ID,
				"error", err,
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create notification job"})
			return
		}

		// On close, post the "Final RCA" Jira comment in the highest-level
		// approver's name. Close is governance-gated on an approved RCA (only the
		// highest level sets status=approved), so reaching here implies the chain
		// is complete. Enqueue only when an approved RCA, a Jira ticket, and an
		// approval chain exist (legacy non-chain RCAs post comment at approval time).
		var levelCount int64
		tx.Model(&models.ApprovalLevel{}).Where("incident_id = ?", incident.ID).Count(&levelCount)
		if levelCount > 0 {
			var approvedRCACount int64
			tx.Model(&models.RCA{}).
				Where("incident_id = ? AND status = ?", incident.ID, string(models.RCAStatusApproved)).
				Count(&approvedRCACount)
			var ticketCount int64
			tx.Model(&models.Ticket{}).Where("incident_id = ?", incident.ID).Count(&ticketCount)
			if approvedRCACount > 0 && ticketCount > 0 {
				finalJob := models.IntegrationJob{
					ID:         uuid.New(),
					IncidentID: incident.ID,
					Type:       "rca.final_approved",
					Provider:   "jira",
					Status:     models.JobPending,
					Metadata:   datatypes.JSONMap{},
					CreatedAt:  time.Now(),
					UpdatedAt:  time.Now(),
				}
				if err := tx.Create(&finalJob).Error; err != nil {
					tx.Rollback()
					slog.ErrorContext(c.Request.Context(),
						"Final RCA job creation failed",
						"incident_id", incident.ID,
						"error", err,
					)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create final RCA job"})
					return
				}
			}
		}
	}

	// Audit log (participates in same transaction)
	audit.Log(
		tx,
		c.GetString("user_oid"),
		c.GetString("user_email"),
		"INCIDENT_TRANSITIONED",
		"incident",
		incident.ID.String(),
	)

	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Transition commit failed",
			"incident_id", incident.ID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transition"})
		return
	}
	if h.onStateChange != nil {
		h.onStateChange(incident.ID, from, to, c.GetString("user_email"))
	}
	backfillImportantURLs(&incident)

	c.JSON(http.StatusOK, incident)
}

// ----------------------------------------------------------------
// TIMELINE
// ----------------------------------------------------------------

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

// ----------------------------------------------------------------
// ATTACHMENT DOWNLOAD
// ----------------------------------------------------------------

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

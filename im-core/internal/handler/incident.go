package handler

import (
	"errors"
	"net/http"

	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type IncidentHandler struct {
	db *gorm.DB
	wf *config.WorkflowConfig
}

func NewIncidentHandler(db *gorm.DB) *IncidentHandler {
	return &IncidentHandler{
		db: db,
		wf: config.GetWorkflow(),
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
		Mode     string `json:"mode"`      // none | create | existing
		BridgeID string `json:"bridge_id"` // when mode = existing
		Name     string `json:"name"`      // display name
	} `json:"bridge"`

	ImportantURLs []string         `json:"important_urls"`
	Attachments   []map[string]any `json:"attachments"`
	Metadata      map[string]any   `json:"metadata"`
}

func (h *IncidentHandler) Create(c *gin.Context) {
	var req createIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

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
			"mode":      req.Bridge.Mode,
			"bridge_id": req.Bridge.BridgeID,
			"name":      req.Bridge.Name,
		}
	}

	if req.Assignment.IncidentCommander != "" {
		metadata["incident_commander"] = req.Assignment.IncidentCommander
	}

	workflowName := req.Workflow.Name
	if workflowName == "" {
		workflowName = h.wf.Name
	}

	incident := &models.Incident{
		ID:           uuid.New(),
		Title:        req.Title,
		Description:  req.Description,
		Severity:     req.Severity,
		Service:      req.Service,
		Team:         req.Assignment.TeamID,
		CustomerID:   req.Customer.CustomerID,
		WorkflowName: workflowName,
		CurrentState: h.wf.InitialState,
		Metadata:     metadata,
		CreatedBy:    uuid.New(), // TODO: populate from auth context
	}

	if err := h.db.Create(incident).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, incident)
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

	c.JSON(http.StatusOK, incidents)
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
		First(&incident, "id = ?", incidentID).Error; err != nil {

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

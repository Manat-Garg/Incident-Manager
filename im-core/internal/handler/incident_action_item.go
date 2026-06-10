package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type IncidentActionItemHandler struct {
	db       *gorm.DB
	registry *engine.PluginRegistry
}

func NewIncidentActionItemHandler(db *gorm.DB, registry *engine.PluginRegistry) *IncidentActionItemHandler {
	return &IncidentActionItemHandler{db: db, registry: registry}
}

// ----------------------------------------------------------------
// DTOs
// ----------------------------------------------------------------

type createActionItemRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Assignee    string `json:"assignee"`
	DueDate     string `json:"due_date"`
}

type updateActionItemRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Assignee    *string `json:"assignee"`
	Status      *string `json:"status"`
	DueDate     *string `json:"due_date"`
}

var validActionItemStatuses = map[string]struct{}{
	"open":        {},
	"in_progress": {},
	"done":        {},
	"cancelled":   {},
}

// ----------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------

func validateActionItemIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func validateActionItemID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid action item ID format")
	}
	return id, nil
}

func parseOptionalDate(dateStr string) (*time.Time, error) {
	if dateStr == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid due_date format, expected YYYY-MM-DD")
	}
	return &t, nil
}

func normalizeActionItem(item models.ActionItem) gin.H {
	resp := gin.H{
		"id":          item.ID.String(),
		"incident_id": item.IncidentID.String(),
		"title":       item.Title,
		"description": item.Description,
		"assignee":    item.Assignee,
		"status":      item.Status,
		"created_at":  item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":  item.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if item.DueDate != nil {
		resp["due_date"] = item.DueDate.Format("2006-01-02")
	}
	if item.ExternalTicketID != nil {
		resp["external_ticket_id"] = *item.ExternalTicketID
	}
	if item.ExternalTicketURL != nil {
		resp["external_ticket_url"] = *item.ExternalTicketURL
	}
	if item.CreatedBy != uuid.Nil {
		resp["created_by"] = item.CreatedBy.String()
	}
	if item.UpdatedBy != uuid.Nil {
		resp["updated_by"] = item.UpdatedBy.String()
	}

	return resp
}

func normalizeActionItems(items []models.ActionItem) []gin.H {
	result := make([]gin.H, 0, len(items))
	for _, item := range items {
		result = append(result, normalizeActionItem(item))
	}
	return result
}

// ----------------------------------------------------------------
// LIST
// ----------------------------------------------------------------

func (h *IncidentActionItemHandler) ListActionItems(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateActionItemIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var items []models.ActionItem
	if err := h.db.
		Where("incident_id = ?", incidentID).
		Order("created_at ASC").
		Find(&items).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"List action items failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"List action items completed",
		"incident_id", incidentID,
		"count", len(items),
	)

	c.JSON(http.StatusOK, gin.H{"action_items": normalizeActionItems(items)})
}

// ----------------------------------------------------------------
// CREATE
// ----------------------------------------------------------------

func (h *IncidentActionItemHandler) CreateActionItem(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateActionItemIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req createActionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := h.db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	var count int64
	if err := tx.Model(&models.Incident{}).Where("id = ?", incidentID).Count(&count).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if count == 0 {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return
	}

	actorID := uuid.Nil
	if oid := c.GetString("user_oid"); oid != "" {
		actorID, _ = uuid.Parse(oid)
	}

	now := time.Now()
	item := models.ActionItem{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Title:      req.Title,
		Status:     string(models.ActionItemOpen),
		CreatedAt:  now,
		UpdatedAt:  now,
		CreatedBy:  actorID,
		UpdatedBy:  actorID,
	}

	if req.Description != "" {
		item.Description = req.Description
	}
	if req.Assignee != "" {
		item.Assignee = req.Assignee
	}
	if dueDate != nil {
		item.DueDate = dueDate
	}

	if err := tx.Create(&item).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Create action item failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create action item"})
		return
	}

	if h.registry != nil {
		if _, err := h.registry.GetTicketingPlugin(); err == nil {
			job := models.IntegrationJob{
				ID:         uuid.New(),
				IncidentID: incidentID,
				Type:       "actionitem.create",
				Provider:   "jira",
				Status:     models.JobPending,
				Metadata: datatypes.JSONMap{
					"action_item_id": item.ID.String(),
				},
			}

			if err := tx.Create(&job).Error; err != nil {
				tx.Rollback()
				slog.ErrorContext(c.Request.Context(),
					"Create action item integration job failed",
					"incident_id", incidentID,
					"action_item_id", item.ID,
					"error", err,
				)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create sync job"})
				return
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create action item commit failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit action item"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"Create action item completed",
		"incident_id", incidentID,
		"action_item_id", item.ID,
	)

	c.JSON(http.StatusCreated, normalizeActionItem(item))
}

// ----------------------------------------------------------------
// UPDATE
// ----------------------------------------------------------------

func (h *IncidentActionItemHandler) UpdateActionItem(c *gin.Context) {
	slog := logger.GetSLogger()

	actionItemID, err := validateActionItemID(c.Param("actionItemId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req updateActionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var item models.ActionItem
	if err := h.db.First(&item, "id = ?", actionItemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "action item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if req.Status != nil {
		if _, ok := validActionItemStatuses[*req.Status]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status, must be one of: open, in_progress, done, cancelled"})
			return
		}
	}

	updates := make(map[string]interface{})

	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Assignee != nil {
		updates["assignee"] = *req.Assignee
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.DueDate != nil {
		if *req.DueDate == "" {
			updates["due_date"] = nil
		} else {
			dueDate, err := parseOptionalDate(*req.DueDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			updates["due_date"] = dueDate
		}
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid fields to update"})
		return
	}

	actorID := uuid.Nil
	if oid := c.GetString("user_oid"); oid != "" {
		actorID, _ = uuid.Parse(oid)
	}

	updates["updated_at"] = time.Now()
	updates["updated_by"] = actorID

	if err := h.db.Model(&item).Updates(updates).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Update action item failed",
			"action_item_id", actionItemID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update action item"})
		return
	}

	if h.registry != nil {
		if _, err := h.registry.GetTicketingPlugin(); err == nil {
			job := models.IntegrationJob{
				ID:         uuid.New(),
				IncidentID: item.IncidentID,
				Type:       "actionitem.update",
				Provider:   "jira",
				Status:     models.JobPending,
				Metadata: datatypes.JSONMap{
					"action_item_id": item.ID.String(),
				},
			}

			if err := h.db.Create(&job).Error; err != nil {
				slog.ErrorContext(c.Request.Context(),
					"Update action item integration job failed",
					"action_item_id", actionItemID,
					"error", err,
				)
			}
		}
	}

	if err := h.db.First(&item, "id = ?", actionItemID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated action item"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"Update action item completed",
		"action_item_id", actionItemID,
	)

	c.JSON(http.StatusOK, normalizeActionItem(item))
}

// ----------------------------------------------------------------
// DELETE
// ----------------------------------------------------------------

func (h *IncidentActionItemHandler) DeleteActionItem(c *gin.Context) {
	slog := logger.GetSLogger()

	actionItemID, err := validateActionItemID(c.Param("actionItemId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var item models.ActionItem
	if err := h.db.First(&item, "id = ?", actionItemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "action item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.Delete(&item).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Delete action item failed",
			"action_item_id", actionItemID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete action item"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"Delete action item completed",
		"action_item_id", actionItemID,
	)

	c.JSON(http.StatusOK, gin.H{"message": "action item deleted"})
}

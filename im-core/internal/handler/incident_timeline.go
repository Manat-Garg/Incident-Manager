package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var ErrIncidentNotFound = fmt.Errorf("incident not found")

var validTimelineTypes = map[string]bool{
	"note":         true,
	"update":       true,
	"state_change": true,
	"attachment":   true,
	"manual":       true,
	"operational":  true,
}

type IncidentTimelineHandler struct {
	db                *gorm.DB
	onTimelineCreated func(entry *models.TimelineEntry)
}

func NewIncidentTimelineHandler(db *gorm.DB) *IncidentTimelineHandler {
	return &IncidentTimelineHandler{db: db}
}
func (h *IncidentTimelineHandler) SetOnTimelineCreatedHook(fn func(entry *models.TimelineEntry)) {
	h.onTimelineCreated = fn
}

type createTimelineEntryRequest struct {
	Content   string                 `json:"content" binding:"required"`
	Title     string                 `json:"title"`
	EntryType string                 `json:"entry_type" binding:"required"`
	Timestamp string                 `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata"`
}

type updateTimelineEntryRequest struct {
	Content   string                 `json:"content"`
	Title     string                 `json:"title"`
	EntryType string                 `json:"entry_type"`
	Timestamp string                 `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata"`
}

func validateTimelineIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func validateTimelineEntryID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid timeline entry ID format")
	}
	return id, nil
}

func validateTimelineMessageType(message string) error {
	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}
	return nil
}

func validateTimelineType(entryType string) error {
	if entryType == "" {
		return fmt.Errorf("entry_type cannot be empty")
	}
	if !validTimelineTypes[entryType] {
		return fmt.Errorf("invalid entry_type: %s", entryType)
	}
	return nil
}

func validateTimelineTimestamp(ts string) (time.Time, error) {
	if ts == "" {
		return time.Time{}, fmt.Errorf("timestamp cannot be empty")
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp format: %s", ts)
	}
	return t, nil
}

func normalizeTimelineEntry(entry *models.TimelineEntry) map[string]interface{} {
	return map[string]interface{}{
		"id":         entry.ID.String(),
		"content":    entry.Message,
		"title":      entry.Title,
		"entry_type": entry.Type,
		"author_id":  entry.Author,
		"created_at": entry.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"editable":   entry.Editable,
		"metadata":   entry.Metadata,
	}
}

func normalizeTimelineEntries(entries []models.TimelineEntry) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(entries))
	for i := range entries {
		result = append(result, normalizeTimelineEntry(&entries[i]))
	}
	return result
}

func fetchIncidentExists(db *gorm.DB, incidentID string) error {
	var count int64
	if err := db.Model(&models.Incident{}).Where("id = ?", incidentID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrIncidentNotFound
	}
	return nil
}

func (h *IncidentTimelineHandler) ListEntries(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateTimelineIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var entries []models.TimelineEntry
	if err := h.db.
		Where("incident_id = ?", incidentID).
		Order("created_at DESC").
		Find(&entries).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"List timeline entries failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"List timeline entries completed",
		"incident_id", incidentID,
		"count", len(entries),
	)

	c.JSON(http.StatusOK, gin.H{"entries": normalizeTimelineEntries(entries)})
}

func (h *IncidentTimelineHandler) CreateEntry(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateTimelineIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req createTimelineEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validateTimelineMessageType(req.Content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validateTimelineType(req.EntryType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Wrap the existence check and insert in a single transaction.
	// The foreign key constraint on IncidentID provides a final safety
	// net against concurrent incident deletions.
	tx := h.db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	if err := fetchIncidentExists(tx, incidentID.String()); err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return
	}

	entry := models.TimelineEntry{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Type:       req.EntryType,
		Author:     c.GetString("user_email"),
		Title:      req.Title,
		Message:    req.Content,
		Editable:   true,
		Metadata:   datatypes.JSONMap(req.Metadata),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if req.Timestamp != "" {
		if ts, err := validateTimelineTimestamp(req.Timestamp); err == nil {
			entry.CreatedAt = ts
		}
	}

	if err := tx.Create(&entry).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Create timeline entry failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create timeline entry"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create timeline entry commit failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit timeline entry"})
		return
	}
	if h.onTimelineCreated != nil {
		h.onTimelineCreated(&entry)
	}

	c.JSON(http.StatusCreated, normalizeTimelineEntry(&entry))
}

func (h *IncidentTimelineHandler) UpdateEntry(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateTimelineIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entryID, err := validateTimelineEntryID(c.Param("timelineId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req updateTimelineEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var entry models.TimelineEntry
	if err := h.db.Where("id = ? AND incident_id = ?", entryID, incidentID).First(&entry).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "timeline entry not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !entry.Editable {
		c.JSON(http.StatusForbidden, gin.H{"error": "this timeline entry cannot be edited"})
		return
	}

	updates := make(map[string]interface{})

	if req.Content != "" {
		if err := validateTimelineMessageType(req.Content); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updates["message"] = req.Content
	}

	if req.Title != "" {
		updates["title"] = req.Title
	}

	if req.EntryType != "" {
		if err := validateTimelineType(req.EntryType); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updates["type"] = req.EntryType
	}

	if req.Metadata != nil {
		updates["metadata"] = datatypes.JSONMap(req.Metadata)
	}

	updates["updated_at"] = time.Now()

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid fields to update"})
		return
	}

	if err := h.db.Model(&entry).Updates(updates).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Update timeline entry failed",
			"entry_id", entryID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update timeline entry"})
		return
	}

	if err := h.db.Where("id = ?", entryID).First(&entry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated entry"})
		return
	}

	c.JSON(http.StatusOK, normalizeTimelineEntry(&entry))
}

func (h *IncidentTimelineHandler) DeleteEntry(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateTimelineIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entryID, err := validateTimelineEntryID(c.Param("timelineId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var entry models.TimelineEntry
	if err := h.db.Where("id = ? AND incident_id = ?", entryID, incidentID).First(&entry).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "timeline entry not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !entry.Editable {
		c.JSON(http.StatusForbidden, gin.H{"error": "this timeline entry cannot be deleted"})
		return
	}

	if err := h.db.Delete(&entry).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Delete timeline entry failed",
			"entry_id", entryID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete timeline entry"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "timeline entry deleted"})
}

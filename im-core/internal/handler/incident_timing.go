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
	"gorm.io/gorm"
)

type IncidentTimingHandler struct {
	db *gorm.DB
}

func NewIncidentTimingHandler(db *gorm.DB) *IncidentTimingHandler {
	return &IncidentTimingHandler{db: db}
}

type stateTimingRequest struct {
	State     string `json:"state" binding:"required"`
	EnteredAt string `json:"entered_at" binding:"required"`
	ExitedAt  string `json:"exited_at"`
}

type StateTimingsResponse struct {
	StateTimings []models.StateTiming `json:"state_timings"`
}

func validateTimingIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func normalizeStateTiming(st *models.StateTiming) map[string]interface{} {
	result := map[string]interface{}{
		"id":          st.ID.String(),
		"incident_id": st.IncidentID.String(),
		"state":       st.State,
		"entered_at":  st.EnteredAt.Format("2006-01-02T15:04:05Z07:00"),
		"created_at":  st.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":  st.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if st.ExitedAt != nil {
		result["exited_at"] = st.ExitedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if st.DurationSeconds != nil {
		result["duration_seconds"] = *st.DurationSeconds
	}

	return result
}

func (h *IncidentTimingHandler) GetStateTimings(c *gin.Context) {
	incidentID, err := validateTimingIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var timings []models.StateTiming
	if err := h.db.
		Where("incident_id = ?", incidentID).
		Order("entered_at ASC").
		Find(&timings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, StateTimingsResponse{StateTimings: timings})
}

func (h *IncidentTimingHandler) UpsertStateTiming(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateTimingIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req stateTimingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.State == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "state cannot be empty"})
		return
	}

	enteredAt, err := time.Parse(time.RFC3339, req.EnteredAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid entered_at format, expected RFC3339"})
		return
	}

	var exitedAt *time.Time
	if req.ExitedAt != "" {
		t, err := time.Parse(time.RFC3339, req.ExitedAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid exited_at format, expected RFC3339"})
			return
		}
		if t.Before(enteredAt) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "exited_at cannot be before entered_at"})
			return
		}
		exitedAt = &t
	}

	var durationSeconds *float64
	if exitedAt != nil {
		d := exitedAt.Sub(enteredAt).Seconds()
		if d < 0 {
			d = 0
		}
		durationSeconds = &d
	}

	var existing models.StateTiming
	err = h.db.Where("incident_id = ? AND state = ?", incidentID, req.State).
		Order("entered_at DESC").
		First(&existing).Error

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			// DB connection error, constraint violation, or other unexpected failure.
			// Do NOT fall through to create — that would risk duplicate records
			// or masking real database problems.
			slog.ErrorContext(c.Request.Context(),
				"UpsertStateTiming: query failed",
				"incident_id", incidentID,
				"state", req.State,
				"error", err,
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query state timing"})
			return
		}
		// Record not found — proceed to create below.
	} else {
		// Existing record found — update it.
		if err := h.db.Model(&existing).Updates(map[string]interface{}{
			"entered_at":       enteredAt,
			"exited_at":        exitedAt,
			"duration_seconds": durationSeconds,
			"updated_at":       time.Now(),
		}).Error; err != nil {
			slog.ErrorContext(c.Request.Context(),
				"Update state timing failed",
				"incident_id", incidentID,
				"state", req.State,
				"error", err,
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update state timing"})
			return
		}

		if err := h.db.Where("id = ?", existing.ID).First(&existing).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated timing"})
			return
		}

		c.JSON(http.StatusOK, normalizeStateTiming(&existing))
		return
	}

	timing := models.StateTiming{
		ID:              uuid.New(),
		IncidentID:      incidentID,
		State:           req.State,
		EnteredAt:       enteredAt,
		ExitedAt:        exitedAt,
		DurationSeconds: durationSeconds,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := h.db.Create(&timing).Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create state timing failed",
			"incident_id", incidentID,
			"state", req.State,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create state timing"})
		return
	}

	c.JSON(http.StatusCreated, normalizeStateTiming(&timing))
}

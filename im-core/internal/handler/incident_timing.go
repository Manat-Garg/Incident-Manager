package handler

import (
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

type StateTimingRecord struct {
	ID              uuid.UUID  `json:"id"`
	IncidentID      uuid.UUID  `json:"incident_id"`
	State           string     `json:"state"`
	EnteredAt       time.Time  `json:"entered_at"`
	ExitedAt        *time.Time `json:"exited_at,omitempty"`
	DurationSeconds *float64   `json:"duration_seconds,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type StateTimingsResponse struct {
	StateTimings []StateTimingRecord `json:"state_timings"`
}

func validateTimingIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func validateStateName(state string) error {
	if state == "" {
		return fmt.Errorf("state name cannot be empty")
	}
	return nil
}

func validateTimingTimestamp(ts string) (time.Time, error) {
	if ts == "" {
		return time.Time{}, fmt.Errorf("timestamp cannot be empty")
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp format: %s", ts)
	}
	return t, nil
}

func validateTimingChain(enteredAt time.Time, exitedAt *time.Time) error {
	if exitedAt != nil && exitedAt.Before(enteredAt) {
		return fmt.Errorf("exited_at cannot be before entered_at")
	}
	return nil
}

func normalizeStateTiming(st *models.StateTiming) map[string]interface{} {
	result := map[string]interface{}{
		"id":         st.ID.String(),
		"incident_id": st.IncidentID.String(),
		"state":      st.State,
		"entered_at": st.EnteredAt.Format("2006-01-02T15:04:05Z07:00"),
		"created_at": st.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at": st.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if st.ExitedAt != nil {
		result["exited_at"] = st.ExitedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if st.DurationSeconds != nil {
		result["duration_seconds"] = *st.DurationSeconds
	}

	return result
}

func normalizeStateTimings(timings []models.StateTiming) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(timings))
	for i := range timings {
		result = append(result, normalizeStateTiming(&timings[i]))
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

	records := make([]StateTimingRecord, 0, len(timings))
	for _, t := range timings {
		records = append(records, StateTimingRecord{
			ID:              t.ID,
			IncidentID:      t.IncidentID,
			State:           t.State,
			EnteredAt:       t.EnteredAt,
			ExitedAt:        t.ExitedAt,
			DurationSeconds: t.DurationSeconds,
			CreatedAt:       t.CreatedAt,
			UpdatedAt:       t.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, StateTimingsResponse{StateTimings: records})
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

	if err == nil {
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

func (h *IncidentTimingHandler) BulkUpdateStateTimings(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateTimingIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req struct {
		StateTimings []stateTimingRequest `json:"state_timings"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := h.db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	var currentTimings datatypes.JSONMap
	if err := tx.Model(&models.Incident{}).
		Where("id = ?", incidentID).
		Pluck("state_timings", &currentTimings).Error; err == nil && currentTimings == nil {
		currentTimings = datatypes.JSONMap{}
	}

	for _, t := range req.StateTimings {
		if t.State == "" || t.EnteredAt == "" {
			continue
		}

		enteredAt, err := time.Parse(time.RFC3339, t.EnteredAt)
		if err != nil {
			continue
		}

		var exitedAt *time.Time
		if t.ExitedAt != "" {
			if ex, err := time.Parse(time.RFC3339, t.ExitedAt); err == nil {
				exitedAt = &ex
			}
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
		err = tx.Where("incident_id = ? AND state = ?", incidentID, t.State).
			Order("entered_at DESC").
			First(&existing).Error

		if err == nil {
			tx.Model(&existing).Updates(map[string]interface{}{
				"entered_at":       enteredAt,
				"exited_at":        exitedAt,
				"duration_seconds": durationSeconds,
				"updated_at":       time.Now(),
			})
		} else {
			tx.Create(&models.StateTiming{
				ID:              uuid.New(),
				IncidentID:      incidentID,
				State:           t.State,
				EnteredAt:       enteredAt,
				ExitedAt:        exitedAt,
				DurationSeconds: durationSeconds,
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
			})
		}

		currentTimings[t.State] = enteredAt
	}

	if err := tx.Model(&models.Incident{}).
		Where("id = ?", incidentID).
		Update("state_timings", currentTimings).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update state timings map"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"Bulk state timings updated",
		"incident_id", incidentID,
		"count", len(req.StateTimings),
	)

	c.JSON(http.StatusOK, gin.H{"message": "state timings updated"})
}

package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type IncidentNoteHandler struct {
	db            *gorm.DB
	onNoteCreated func(note *models.Note)
}

func NewIncidentNoteHandler(db *gorm.DB) *IncidentNoteHandler {
	return &IncidentNoteHandler{
		db: db,
	}
}

func (h *IncidentNoteHandler) SetOnNoteCreatedHook(fn func(note *models.Note)) {
	h.onNoteCreated = fn
}

type createNoteRequest struct {
	Text string `json:"text" binding:"required"`
}

func validateNoteIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func createNote(db *gorm.DB, incidentID uuid.UUID, text, author string) (*models.Note, error) {
	now := time.Now()

	note := &models.Note{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Text:       text,
		Author:     author,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := db.Create(note).Error; err != nil {
		return nil, err
	}

	return note, nil
}

func getNotesByIncidentID(db *gorm.DB, incidentID uuid.UUID) ([]models.Note, error) {
	var notes []models.Note

	err := db.
		Where("incident_id = ?", incidentID).
		Order("created_at ASC").
		Find(&notes).Error

	return notes, err
}

func (h *IncidentNoteHandler) ListNotes(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateNoteIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	notes, err := getNotesByIncidentID(h.db, incidentID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"List notes failed",
			"incident_id", incidentID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := normalizeNotes(notes)

	c.JSON(http.StatusOK, gin.H{"notes": responses})
}

func (h *IncidentNoteHandler) CreateNote(c *gin.Context) {
	slog := logger.GetSLogger()

	incidentID, err := validateNoteIncidentID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req createNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Text == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "text cannot be empty"})
		return
	}

	author := c.GetString("user_email")
	if author == "" {
		author = c.GetString("user_oid")
	}
	if author == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unable to determine authenticated user"})
		return
	}

	created, err := createNote(h.db, incidentID, req.Text, author)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create note failed",
			"incident_id", incidentID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create note"})
		return
	}

	//HOOK TRIGGER
	if h.onNoteCreated != nil {
		h.onNoteCreated(created)
	}

	resp := normalizeNote(*created)

	c.JSON(http.StatusCreated, resp)
}

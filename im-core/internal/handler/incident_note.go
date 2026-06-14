package handler

import (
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

type IncidentNoteHandler struct {
	db       *gorm.DB
	registry *engine.PluginRegistry

	onNoteCreated func(note *models.Note)
}

func NewIncidentNoteHandler(db *gorm.DB, registry *engine.PluginRegistry) *IncidentNoteHandler {
	return &IncidentNoteHandler{db: db, registry: registry}
}

func (h *IncidentNoteHandler) SetOnNoteCreatedHook(fn func(note *models.Note)) {
	h.onNoteCreated = fn
}

type createNoteRequest struct {
	Text string `json:"text" binding:"required"`
}

type noteAuthorInfo struct {
	authorID          string
	authorEmail       string
	authorDisplayName string
	authorRaw         string
}

func extractAuthorInfo(c *gin.Context) *noteAuthorInfo {
	userEmail := c.GetString("user_email")
	userOID := c.GetString("user_oid")
	userName := c.GetString("user_name")

	if userEmail == "" && userOID == "" {
		return nil
	}

	displayName := userName
	if displayName == "" {
		displayName = userEmail
	}
	if displayName == "" {
		displayName = userOID
	}

	return &noteAuthorInfo{
		authorID:          userOID,
		authorEmail:       userEmail,
		authorDisplayName: displayName,
		authorRaw:         userEmail,
	}
}

func validateNoteIncidentID(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid incident ID format")
	}
	return id, nil
}

func createNote(db *gorm.DB, incidentID uuid.UUID, text string, author *noteAuthorInfo) (*models.Note, error) {
	now := time.Now()

	note := &models.Note{
		ID:                uuid.New(),
		IncidentID:        incidentID,
		Text:              text,
		Author:            author.authorRaw,
		AuthorID:          author.authorID,
		AuthorEmail:       author.authorEmail,
		AuthorDisplayName: author.authorDisplayName,
		CreatedAt:         now,
		UpdatedAt:         now,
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

	author := extractAuthorInfo(c)
	if author == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unable to determine authenticated user"})
		return
	}

	slog.DebugContext(c.Request.Context(),
		"Note author info extracted",
		"author_id", author.authorID,
		"author_email", author.authorEmail,
		"author_display_name", author.authorDisplayName,
	)

	tx := h.db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	created, err := createNote(tx, incidentID, req.Text, author)
	if err != nil {
		tx.Rollback()
		slog.ErrorContext(c.Request.Context(),
			"Create note failed",
			"incident_id", incidentID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create note"})
		return
	}

	//FIRST → trigger integration job (main branch logic)
	if h.registry != nil {
		if plugin, err := h.registry.GetTicketingPlugin(); err == nil && plugin != nil {
			job := models.IntegrationJob{
				ID:         uuid.New(),
				IncidentID: incidentID,
				Type:       "note.create",
				Provider:   "jira",
				Status:     models.JobPending,
				Metadata: datatypes.JSONMap{
					"note_id": created.ID.String(),
				},
			}

			if err := tx.Create(&job).Error; err != nil {
				tx.Rollback()
				slog.ErrorContext(c.Request.Context(),
					"Create note integration job failed",
					"incident_id", incidentID,
					"note_id", created.ID,
					"error", err,
				)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create sync job"})
				return
			}
		}
	}

	//THEN commit DB (important ordering)
	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(c.Request.Context(),
			"Create note commit failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit note"})
		return
	}

	//AFTER COMMIT → trigger summary pipeline hook (YOUR logic)
	if h.onNoteCreated != nil {
		h.onNoteCreated(created)
	}

	resp := normalizeNote(*created)

	slog.InfoContext(c.Request.Context(),
		"Create note completed",
		"incident_id", incidentID,
		"note_id", created.ID,
	)

	c.JSON(http.StatusCreated, resp)
}

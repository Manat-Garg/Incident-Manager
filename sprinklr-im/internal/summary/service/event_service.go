package service

import (
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type EventService struct {
	db *gorm.DB
}

func NewEventService(db *gorm.DB) *EventService {
	return &EventService{
		db: db,
	}
}

// ✅ AddNoteEvent converts a Note into a ContextEvent
func (s *EventService) AddNoteEvent(note *models.Note) error {

	event := &models.ContextEvent{
		ID:         uuid.New(),
		IncidentID: note.IncidentID,

		Source:    "note",
		SourceID:  note.ID.String(),
		EventType: "note_added",

		OccurredAt: note.CreatedAt,
		Author:     note.Author,
		Text:       note.Text,
	}

	return s.db.Create(event).Error
}

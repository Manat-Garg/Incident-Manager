package service

import (
	"fmt"
	"time"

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

func (s *EventService) AddTimelineEvent(entry *models.TimelineEntry) error {
	return s.addEvent(models.ContextEvent{
		ID:         uuid.New(),
		IncidentID: entry.IncidentID,
		Source:     "timeline",
		SourceID:   entry.ID.String(),
		EventType:  entry.Type,
		Text:       entry.Message,
		Author:     entry.Author,
		OccurredAt: entry.CreatedAt,
	})
}

func (s *EventService) AddStateChangeEvent(
	incidentID uuid.UUID,
	from string,
	to string,
	author string,
) error {

	return s.addEvent(models.ContextEvent{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Source:     "incident",
		EventType:  "state_change",
		Text:       fmt.Sprintf("Moved from %s to %s", from, to),
		Author:     author,
		OccurredAt: time.Now(),
		Metadata: map[string]interface{}{
			"from": from,
			"to":   to,
		},
	})
}

func (s *EventService) addEvent(e models.ContextEvent) error {
	e.ID = uuid.New()
	e.IngestedAt = time.Now()

	return s.db.Create(&e).Error
}

func (s *EventService) AddIncidentCreatedEvent(incident *models.Incident) error {
	return s.addEvent(models.ContextEvent{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Source:     "incident",
		EventType:  "created",
		Text:       fmt.Sprintf("Incident created: %s", incident.Title),
		Author:     incident.CreatedBy.String(),
		OccurredAt: incident.CreatedAt,
	})
}

func (s *EventService) AddIncidentUpdatedEvent(incidentID uuid.UUID) error {
	return s.addEvent(models.ContextEvent{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Source:     "incident",
		EventType:  "updated",
		Text:       "Incident updated",
		OccurredAt: time.Now(),
	})
}

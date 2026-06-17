package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// RCAService provides CRUD operations for RCA records.
type RCAService struct {
	db *gorm.DB
}

// NewRCAService creates a new RCA service.
func NewRCAService(db *gorm.DB) *RCAService {
	return &RCAService{db: db}
}

// GetOrCreate returns the existing RCA for an incident, or creates an empty draft.
func (s *RCAService) GetOrCreate(ctx context.Context, incidentID uuid.UUID) (*models.RCA, error) {
	var rca models.RCA
	err := s.db.WithContext(ctx).Where("incident_id = ?", incidentID).First(&rca).Error
	if err == nil {
		return &rca, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Create empty draft
	rca = models.RCA{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Content:    datatypes.JSONMap{},
		Status:     string(models.RCAStatusDraft),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&rca).Error; err != nil {
		if findErr := s.db.WithContext(ctx).Where("incident_id = ?", incidentID).First(&rca).Error; findErr == nil {
			return &rca, nil
		}
		return nil, fmt.Errorf("failed to create RCA: %w", err)
	}

	return &rca, nil
}

// Update updates the RCA content for an incident. Creates one if it does not exist.
// Returns the RCA, a boolean indicating whether it was created, and any error.
func (s *RCAService) Update(ctx context.Context, incidentID uuid.UUID, content datatypes.JSONMap) (*models.RCA, bool, error) {
	var rca models.RCA
	err := s.db.WithContext(ctx).Where("incident_id = ?", incidentID).First(&rca).Error
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, false, err
		}
		// Create new
		rca = models.RCA{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Content:    content,
			Status:     string(models.RCAStatusDraft),
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := s.db.WithContext(ctx).Create(&rca).Error; err != nil {
			if findErr := s.db.WithContext(ctx).Where("incident_id = ?", incidentID).First(&rca).Error; findErr == nil {
				rca.Content = content
				rca.UpdatedAt = time.Now()
				if saveErr := s.db.WithContext(ctx).Save(&rca).Error; saveErr != nil {
					return nil, false, fmt.Errorf("failed to update RCA after concurrent create: %w", saveErr)
				}
				return &rca, false, nil
			}
			return nil, false, fmt.Errorf("failed to create RCA: %w", err)
		}
		return &rca, true, nil
	}

	// Update existing
	rca.Content = content
	rca.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(&rca).Error; err != nil {
		return nil, false, fmt.Errorf("failed to update RCA: %w", err)
	}
	return &rca, false, nil
}

// ApproveWithSideEffects approves an RCA and records all approval side effects atomically.
func (s *RCAService) ApproveWithSideEffects(ctx context.Context, incidentID uuid.UUID, approvedBy, approvedByName string, createJiraJob bool) (*models.RCA, error) {
	var approved *models.RCA
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rca, err := s.approve(ctx, tx, incidentID, approvedBy, approvedByName)
		if err != nil {
			return err
		}
		approved = rca

		// Prefer the display name in the human-readable timeline message.
		approverLabel := approvedByName
		if approverLabel == "" {
			approverLabel = approvedBy
		}
		if err := s.createTimelineEntry(ctx, tx, incidentID, "rca_approved", fmt.Sprintf("RCA approved by %s", approverLabel), approvedBy); err != nil {
			return fmt.Errorf("failed to create timeline entry: %w", err)
		}

		if createJiraJob {
			hasTicket, err := s.incidentHasJiraTicket(ctx, tx, incidentID)
			if err != nil {
				return fmt.Errorf("failed to check Jira ticket: %w", err)
			}
			if hasTicket {
				if err := s.createRCAApprovedJob(ctx, tx, incidentID, rca.ID); err != nil {
					return fmt.Errorf("failed to create Jira sync job: %w", err)
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}

func (s *RCAService) approve(ctx context.Context, db *gorm.DB, incidentID uuid.UUID, approvedBy, approvedByName string) (*models.RCA, error) {
	var rca models.RCA
	if err := db.WithContext(ctx).Where("incident_id = ?", incidentID).First(&rca).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("RCA does not exist")
		}
		return nil, err
	}

	if rca.Status == string(models.RCAStatusApproved) {
		return &rca, nil
	}

	if !rca.HasContent() {
		return nil, fmt.Errorf("RCA content cannot be empty")
	}

	now := time.Now()
	rca.Status = string(models.RCAStatusApproved)
	rca.ApprovedBy = approvedBy
	rca.ApprovedByName = approvedByName
	rca.ApprovedAt = &now
	rca.UpdatedAt = now

	if err := db.WithContext(ctx).Save(&rca).Error; err != nil {
		return nil, fmt.Errorf("failed to approve RCA: %w", err)
	}

	return &rca, nil
}

// CreateTimelineEntry creates a timeline entry for an RCA event.
func (s *RCAService) CreateTimelineEntry(incidentID uuid.UUID, entryType, message, author string) error {
	return s.createTimelineEntry(context.Background(), s.db, incidentID, entryType, message, author)
}

func (s *RCAService) createTimelineEntry(ctx context.Context, db *gorm.DB, incidentID uuid.UUID, entryType, message, author string) error {
	timeline := models.TimelineEntry{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Type:       entryType,
		Message:    message,
		Author:     author,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	return db.WithContext(ctx).Create(&timeline).Error
}

// CreateRCAApprovedJob creates an integration job to sync the approved RCA to Jira.
func (s *RCAService) CreateRCAApprovedJob(incidentID uuid.UUID, rcaID uuid.UUID) error {
	return s.createRCAApprovedJob(context.Background(), s.db, incidentID, rcaID)
}

func (s *RCAService) createRCAApprovedJob(ctx context.Context, db *gorm.DB, incidentID uuid.UUID, rcaID uuid.UUID) error {
	job := models.IntegrationJob{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Type:       "rca.approved",
		Provider:   "jira",
		Status:     models.JobPending,
		Metadata: datatypes.JSONMap{
			"rca_id": rcaID.String(),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return db.WithContext(ctx).Create(&job).Error
}

// IncidentHasJiraTicket returns true if the incident has a linked Jira ticket.
func (s *RCAService) IncidentHasJiraTicket(incidentID uuid.UUID) bool {
	hasTicket, err := s.incidentHasJiraTicket(context.Background(), s.db, incidentID)
	return err == nil && hasTicket
}

func (s *RCAService) incidentHasJiraTicket(ctx context.Context, db *gorm.DB, incidentID uuid.UUID) (bool, error) {
	var count int64
	if err := db.WithContext(ctx).Model(&models.Ticket{}).
		Where("incident_id = ?", incidentID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetJiraTicket returns the Jira ticket for an incident, if any.
func (s *RCAService) GetJiraTicket(incidentID uuid.UUID) (*models.Ticket, error) {
	var ticket models.Ticket
	if err := s.db.Where("incident_id = ?", incidentID).First(&ticket).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

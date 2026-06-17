package service

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type StakeholderService struct {
	db *gorm.DB
}

func NewStakeholderService(db *gorm.DB) *StakeholderService {
	return &StakeholderService{
		db: db,
	}
}

type StakeholderInfo struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"displayName"`
	Email       string    `json:"email"`
	AddedBy     string    `json:"addedBy"`
	AddedAt     time.Time `json:"addedAt"`
}

type AddStakeholderEntry struct {
	UserID      string
	DisplayName string
	Email       string
}

func (s *StakeholderService) AddStakeholders(ctx context.Context, incidentID uuid.UUID, entries []AddStakeholderEntry, addedBy string) ([]StakeholderInfo, error) {
	start := time.Now()

	tx := s.db.Begin()
	if tx.Error != nil {
		slog.ErrorContext(ctx, "stakeholder service: failed to begin transaction",
			"incident_id", incidentID,
			"error", tx.Error,
		)
		return nil, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var incident models.Incident
	if err := tx.Select("id").First(&incident, "id = ?", incidentID).Error; err != nil {
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			return nil, ErrIncidentNotFound
		}
		slog.ErrorContext(ctx, "stakeholder service: failed to find incident",
			"incident_id", incidentID,
			"error", err,
		)
		return nil, err
	}

	var added = make([]StakeholderInfo, 0)

	for _, entry := range entries {
		var existing models.IncidentStakeholder
		err := tx.Where("incident_id = ? AND user_id = ?", incidentID, entry.UserID).First(&existing).Error
		if err == nil {
			continue
		}
		if err != gorm.ErrRecordNotFound {
			tx.Rollback()
			slog.ErrorContext(ctx, "stakeholder service: failed to check existing stakeholder",
				"incident_id", incidentID,
				"user_id", entry.UserID,
				"error", err,
			)
			return added, err
		}

		stakeholder := models.IncidentStakeholder{
			ID:          uuid.New(),
			IncidentID:  incidentID,
			UserID:      entry.UserID,
			DisplayName: entry.DisplayName,
			Email:       entry.Email,
			AddedBy:     addedBy,
			AddedAt:     time.Now().UTC(),
		}

		if err := tx.Create(&stakeholder).Error; err != nil {
			tx.Rollback()
			slog.ErrorContext(ctx, "stakeholder service: failed to add stakeholder",
				"incident_id", incidentID,
				"user_id", entry.UserID,
				"error", err,
			)
			return added, err
		}

		added = append(added, StakeholderInfo{
			ID:          stakeholder.UserID,
			DisplayName: stakeholder.DisplayName,
			Email:       stakeholder.Email,
			AddedBy:     addedBy,
			AddedAt:     stakeholder.AddedAt,
		})
	}

	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(ctx, "stakeholder service: failed to commit transaction",
			"incident_id", incidentID,
			"error", err,
		)
		return added, err
	}

	duration := time.Since(start)
	slog.InfoContext(ctx, "stakeholder service: add complete",
		"incident_id", incidentID,
		"added_count", len(added),
		"duration_ms", duration.Milliseconds(),
	)

	return added, nil
}

func (s *StakeholderService) RemoveStakeholder(ctx context.Context, incidentID uuid.UUID, userID string) error {
	start := time.Now()

	result := s.db.Where("incident_id = ? AND user_id = ?", incidentID, userID).Delete(&models.IncidentStakeholder{})
	if result.Error != nil {
		slog.ErrorContext(ctx, "stakeholder service: failed to remove stakeholder",
			"incident_id", incidentID,
			"user_id", userID,
			"error", result.Error,
		)
		return result.Error
	}

	if result.RowsAffected == 0 {
		slog.InfoContext(ctx, "stakeholder service: remove no-op - stakeholder not found",
			"incident_id", incidentID,
			"user_id", userID,
		)
		return ErrStakeholderNotFound
	}

	duration := time.Since(start)
	slog.InfoContext(ctx, "stakeholder service: remove complete",
		"incident_id", incidentID,
		"user_id", userID,
		"deleted_count", result.RowsAffected,
		"duration_ms", duration.Milliseconds(),
	)

	return nil
}

func (s *StakeholderService) GetStakeholders(ctx context.Context, incidentID uuid.UUID) ([]StakeholderInfo, error) {
	start := time.Now()

	var stakeholders []models.IncidentStakeholder
	if err := s.db.Where("incident_id = ?", incidentID).Order("added_at ASC").Find(&stakeholders).Error; err != nil {
		slog.ErrorContext(ctx, "stakeholder service: failed to fetch stakeholders",
			"incident_id", incidentID,
			"error", err,
		)
		return nil, err
	}

	result := make([]StakeholderInfo, 0, len(stakeholders))
	for _, sh := range stakeholders {
		result = append(result, StakeholderInfo{
			ID:          sh.UserID,
			DisplayName: sh.DisplayName,
			Email:       sh.Email,
			AddedBy:     sh.AddedBy,
			AddedAt:     sh.AddedAt,
		})
	}

	duration := time.Since(start)
	slog.InfoContext(ctx, "stakeholder service: get complete",
		"incident_id", incidentID,
		"count", len(result),
		"duration_ms", duration.Milliseconds(),
	)

	return result, nil
}

// IsAssignedStakeholder reports whether the given user — identified by Entra
// OID and/or email — is an assigned stakeholder of the incident, and whether
// the incident has any stakeholders assigned at all.
//
// Callers use hasAny to decide policy: when an incident has stakeholders, only
// they may perform stakeholder-gated actions (e.g. RCA approval); when it has
// none, the action falls back to normal RBAC.
func (s *StakeholderService) IsAssignedStakeholder(ctx context.Context, incidentID uuid.UUID, userID, email string) (isStakeholder bool, hasAny bool, err error) {
	var stakeholders []models.IncidentStakeholder
	if err := s.db.WithContext(ctx).Where("incident_id = ?", incidentID).Find(&stakeholders).Error; err != nil {
		slog.ErrorContext(ctx, "stakeholder service: membership check failed",
			"incident_id", incidentID,
			"error", err,
		)
		return false, false, err
	}

	if len(stakeholders) == 0 {
		return false, false, nil
	}

	uid := strings.TrimSpace(userID)
	em := strings.ToLower(strings.TrimSpace(email))
	for _, sh := range stakeholders {
		if uid != "" && sh.UserID == uid {
			return true, true, nil
		}
		if em != "" && strings.ToLower(strings.TrimSpace(sh.Email)) == em {
			return true, true, nil
		}
	}

	return false, true, nil
}

var ErrIncidentNotFound = &IncidentNotFoundError{}

type IncidentNotFoundError struct{}

func (e *IncidentNotFoundError) Error() string {
	return "incident not found"
}

var ErrStakeholderNotFound = &StakeholderNotFoundError{}

type StakeholderNotFoundError struct{}

func (e *StakeholderNotFoundError) Error() string {
	return "stakeholder not found"
}

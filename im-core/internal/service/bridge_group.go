package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type BridgeGroupService struct {
	db *gorm.DB
}

func NewBridgeGroupService(db *gorm.DB) *BridgeGroupService {
	return &BridgeGroupService{db: db}
}

type BridgeGroupListItem struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	MemberCount int64     `json:"memberCount"`
}

type BridgeGroupDetail struct {
	ID        uuid.UUID              `json:"id"`
	Name      string                 `json:"name"`
	Members   []BridgeGroupMemberOut `json:"members"`
}

type BridgeGroupMemberOut struct {
	ID          uuid.UUID `json:"id"`
	UserID      string    `json:"userId"`
	DisplayName string    `json:"displayName"`
	Email       string    `json:"email"`
	CreatedAt   time.Time `json:"createdAt"`
}

type AddMemberEntry struct {
	UserID      string
	DisplayName string
	Email       string
}

var (
	ErrGroupNameRequired   = errors.New("group name is required")
	ErrGroupNameTooLong    = errors.New("group name must be 1-100 characters")
	ErrGroupNameDuplicate  = errors.New("a group with this name already exists")
	ErrGroupNotFound       = errors.New("bridge group not found")
	ErrMemberDisplayName   = errors.New("display name is required for each member")
	ErrMemberEmailRequired = errors.New("email is required for each member")
)

func validateGroupName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrGroupNameRequired
	}
	if len(name) > 100 {
		return ErrGroupNameTooLong
	}
	return nil
}

func (s *BridgeGroupService) List(ctx context.Context) ([]BridgeGroupListItem, error) {
	start := time.Now()

	var groups []models.BridgeGroup
	if err := s.db.Order("created_at DESC").Find(&groups).Error; err != nil {
		slog.ErrorContext(ctx, "bridge group service: list failed", "error", err)
		return nil, err
	}

	result := make([]BridgeGroupListItem, 0, len(groups))
	for _, g := range groups {
		var count int64
		s.db.Model(&models.BridgeGroupMember{}).Where("group_id = ?", g.ID).Count(&count)
		result = append(result, BridgeGroupListItem{
			ID:          g.ID,
			Name:        g.Name,
			MemberCount: count,
		})
	}

	slog.InfoContext(ctx, "bridge group service: list complete",
		"count", len(result), "duration_ms", time.Since(start).Milliseconds())
	return result, nil
}

func (s *BridgeGroupService) Create(ctx context.Context, name, createdBy string) (*BridgeGroupDetail, error) {
	start := time.Now()

	name = strings.TrimSpace(name)
	if err := validateGroupName(name); err != nil {
		return nil, err
	}

	var existing models.BridgeGroup
	err := s.db.Where("LOWER(name) = LOWER(?)", name).First(&existing).Error
	if err == nil {
		return nil, ErrGroupNameDuplicate
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		slog.ErrorContext(ctx, "bridge group service: uniqueness check failed", "error", err)
		return nil, err
	}

	now := time.Now().UTC()
	group := models.BridgeGroup{
		ID:        uuid.New(),
		Name:      name,
		CreatedBy: createdBy,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.db.Create(&group).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, ErrGroupNameDuplicate
		}
		slog.ErrorContext(ctx, "bridge group service: create failed", "error", err)
		return nil, err
	}

	slog.InfoContext(ctx, "bridge group service: create complete",
		"group_id", group.ID, "duration_ms", time.Since(start).Milliseconds())

	return &BridgeGroupDetail{
		ID:      group.ID,
		Name:    group.Name,
		Members: []BridgeGroupMemberOut{},
	}, nil
}

func (s *BridgeGroupService) GetByID(ctx context.Context, id uuid.UUID) (*BridgeGroupDetail, error) {
	start := time.Now()

	var group models.BridgeGroup
	if err := s.db.Preload("Members").First(&group, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGroupNotFound
		}
		slog.ErrorContext(ctx, "bridge group service: get failed", "group_id", id, "error", err)
		return nil, err
	}

	members := make([]BridgeGroupMemberOut, 0, len(group.Members))
	for _, m := range group.Members {
		members = append(members, BridgeGroupMemberOut{
			ID:          m.ID,
			UserID:      m.UserID,
			DisplayName: m.DisplayName,
			Email:       m.Email,
			CreatedAt:   m.CreatedAt,
		})
	}

	slog.InfoContext(ctx, "bridge group service: get complete",
		"group_id", id, "member_count", len(members), "duration_ms", time.Since(start).Milliseconds())

	return &BridgeGroupDetail{
		ID:      group.ID,
		Name:    group.Name,
		Members: members,
	}, nil
}

func (s *BridgeGroupService) Update(ctx context.Context, id uuid.UUID, name string) (*BridgeGroupDetail, error) {
	start := time.Now()

	name = strings.TrimSpace(name)
	if err := validateGroupName(name); err != nil {
		return nil, err
	}

	var group models.BridgeGroup
	if err := s.db.First(&group, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGroupNotFound
		}
		slog.ErrorContext(ctx, "bridge group service: update lookup failed", "group_id", id, "error", err)
		return nil, err
	}

	var duplicate models.BridgeGroup
	err := s.db.Where("LOWER(name) = LOWER(?) AND id != ?", name, id).First(&duplicate).Error
	if err == nil {
		return nil, ErrGroupNameDuplicate
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		slog.ErrorContext(ctx, "bridge group service: update uniqueness check failed", "error", err)
		return nil, err
	}

	group.Name = name
	group.UpdatedAt = time.Now().UTC()

	if err := s.db.Save(&group).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, ErrGroupNameDuplicate
		}
		slog.ErrorContext(ctx, "bridge group service: update failed", "group_id", id, "error", err)
		return nil, err
	}

	slog.InfoContext(ctx, "bridge group service: update complete",
		"group_id", id, "duration_ms", time.Since(start).Milliseconds())

	return &BridgeGroupDetail{
		ID:      group.ID,
		Name:    group.Name,
		Members: []BridgeGroupMemberOut{},
	}, nil
}

func (s *BridgeGroupService) Delete(ctx context.Context, id uuid.UUID) error {
	start := time.Now()

	var group models.BridgeGroup
	if err := s.db.First(&group, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrGroupNotFound
		}
		slog.ErrorContext(ctx, "bridge group service: delete lookup failed", "group_id", id, "error", err)
		return err
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Where("group_id = ?", id).Delete(&models.BridgeGroupMember{}).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(ctx, "bridge group service: cascade delete members failed", "group_id", id, "error", err)
		return err
	}

	if err := tx.Delete(&group).Error; err != nil {
		tx.Rollback()
		slog.ErrorContext(ctx, "bridge group service: delete failed", "group_id", id, "error", err)
		return err
	}

	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(ctx, "bridge group service: delete commit failed", "group_id", id, "error", err)
		return err
	}

	slog.InfoContext(ctx, "bridge group service: delete complete",
		"group_id", id, "duration_ms", time.Since(start).Milliseconds())
	return nil
}

func (s *BridgeGroupService) AddMembers(ctx context.Context, groupID uuid.UUID, entries []AddMemberEntry) ([]BridgeGroupMemberOut, error) {
	start := time.Now()

	var group models.BridgeGroup
	if err := s.db.Select("id").First(&group, "id = ?", groupID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGroupNotFound
		}
		slog.ErrorContext(ctx, "bridge group service: add members group lookup failed", "group_id", groupID, "error", err)
		return nil, err
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	added := make([]BridgeGroupMemberOut, 0)

	for _, entry := range entries {
		var existing models.BridgeGroupMember
		err := tx.Where("group_id = ? AND user_id = ?", groupID, entry.UserID).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			slog.ErrorContext(ctx, "bridge group service: duplicate check failed",
				"group_id", groupID, "user_id", entry.UserID, "error", err)
			return added, err
		}

		member := models.BridgeGroupMember{
			ID:          uuid.New(),
			GroupID:     groupID,
			UserID:      entry.UserID,
			DisplayName: entry.DisplayName,
			Email:       entry.Email,
			CreatedAt:   time.Now().UTC(),
		}

		if err := tx.Create(&member).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
				continue
			}
			tx.Rollback()
			slog.ErrorContext(ctx, "bridge group service: add member failed",
				"group_id", groupID, "user_id", entry.UserID, "error", err)
			return added, err
		}

		added = append(added, BridgeGroupMemberOut{
			ID:          member.ID,
			UserID:      member.UserID,
			DisplayName: member.DisplayName,
			Email:       member.Email,
			CreatedAt:   member.CreatedAt,
		})
	}

	if err := tx.Commit().Error; err != nil {
		slog.ErrorContext(ctx, "bridge group service: add members commit failed", "group_id", groupID, "error", err)
		return added, err
	}

	slog.InfoContext(ctx, "bridge group service: add members complete",
		"group_id", groupID, "added_count", len(added), "duration_ms", time.Since(start).Milliseconds())
	return added, nil
}

func (s *BridgeGroupService) RemoveMember(ctx context.Context, groupID uuid.UUID, memberID uuid.UUID) error {
	start := time.Now()

	result := s.db.Where("id = ? AND group_id = ?", memberID, groupID).Delete(&models.BridgeGroupMember{})
	if result.Error != nil {
		slog.ErrorContext(ctx, "bridge group service: remove member failed",
			"group_id", groupID, "member_id", memberID, "error", result.Error)
		return result.Error
	}

	slog.InfoContext(ctx, "bridge group service: remove member complete",
		"group_id", groupID, "member_id", memberID, "duration_ms", time.Since(start).Milliseconds())
	return nil
}

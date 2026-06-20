package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Approval-chain sentinel errors.
var (
	ErrIncidentClosed     = errors.New("incident is closed; approval chain is locked")
	ErrLevelNotFound      = errors.New("approval level not found")
	ErrLevelHasNoOwners   = errors.New("approval level has no owners")
	ErrNotLevelOwner      = errors.New("Only assigned owners of this level can approve.")
	ErrLowerLevelsPending = errors.New("Approval from lower levels is still pending.")
	ErrLevelAlreadyDone   = errors.New("this level is already approved")
	ErrLevelNotEmpty      = errors.New("cannot remove a level that still has owners")
	ErrLevelNotLast       = errors.New("only the highest level can be removed")
	ErrRCAEmpty           = errors.New("RCA content cannot be empty")
	ErrPrevLevelEmpty     = errors.New("Add at least one owner to the current level before adding another level.")
	ErrOwnerExists        = errors.New("This person is already an owner in this incident; an owner can only belong to one level.")
)

// ApprovalLevelService manages an incident's hierarchical RCA approval chain:
// ordered levels, the owners within each level, and per-level approvals.
type ApprovalLevelService struct {
	db *gorm.DB
}

func NewApprovalLevelService(db *gorm.DB) *ApprovalLevelService {
	return &ApprovalLevelService{db: db}
}

// ── View DTOs ───────────────────────────────────────────────────────────────

type OwnerInfo struct {
	UserID      string `json:"userId"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
}

type LevelView struct {
	Level          int         `json:"level"`
	Owners         []OwnerInfo `json:"owners"`
	Approved       bool        `json:"approved"`
	ApprovedBy     string      `json:"approvedBy,omitempty"`
	ApprovedByName string      `json:"approvedByName,omitempty"`
	ApprovedAt     *time.Time  `json:"approvedAt,omitempty"`
}

type ChainView struct {
	Levels          []LevelView `json:"levels"`
	PendingLevel    int         `json:"pendingLevel"`    // lowest approvable-but-unapproved level; 0 if none
	HighestLevel    int         `json:"highestLevel"`    // max defined level order; 0 if none
	HighestApproved bool        `json:"highestApproved"` // final authority has approved
	IncidentClosed  bool        `json:"incidentClosed"`
	EditedPending   bool        `json:"editedPending"`
}

// ── Reads ─────────────────────────────────────────────────────────────────

// GetChain returns the full approval-chain state for an incident.
func (s *ApprovalLevelService) GetChain(ctx context.Context, incidentID uuid.UUID) (*ChainView, error) {
	var levels []models.ApprovalLevel
	if err := s.db.WithContext(ctx).
		Where("incident_id = ?", incidentID).
		Order("level_order ASC").
		Find(&levels).Error; err != nil {
		return nil, err
	}

	var owners []models.IncidentStakeholder
	if err := s.db.WithContext(ctx).
		Where("incident_id = ?", incidentID).
		Order("added_at ASC").
		Find(&owners).Error; err != nil {
		return nil, err
	}

	var approvals []models.RCALevelApproval
	if err := s.db.WithContext(ctx).
		Where("incident_id = ?", incidentID).
		Find(&approvals).Error; err != nil {
		return nil, err
	}
	approvalByLevel := make(map[int]models.RCALevelApproval, len(approvals))
	for _, a := range approvals {
		approvalByLevel[a.Level] = a
	}

	ownersByLevel := make(map[int][]OwnerInfo)
	for _, o := range owners {
		ownersByLevel[o.Level] = append(ownersByLevel[o.Level], OwnerInfo{
			UserID:      o.UserID,
			DisplayName: o.DisplayName,
			Email:       o.Email,
		})
	}

	view := &ChainView{Levels: make([]LevelView, 0, len(levels))}

	// Incident closed?
	var inc models.Incident
	if err := s.db.WithContext(ctx).Select("current_state").First(&inc, "id = ?", incidentID).Error; err == nil {
		view.IncidentClosed = strings.EqualFold(inc.CurrentState, "closed")
	}

	// RCA edited-pending flag.
	var rca models.RCA
	if err := s.db.WithContext(ctx).Select("edited_pending").Where("incident_id = ?", incidentID).First(&rca).Error; err == nil {
		view.EditedPending = rca.EditedPending
	}

	for _, lvl := range levels {
		levelOwners := ownersByLevel[lvl.LevelOrder]
		if levelOwners == nil {
			levelOwners = []OwnerInfo{}
		}
		lv := LevelView{
			Level:  lvl.LevelOrder,
			Owners: levelOwners,
		}
		if a, ok := approvalByLevel[lvl.LevelOrder]; ok {
			lv.Approved = true
			lv.ApprovedBy = a.ApprovedBy
			lv.ApprovedByName = a.ApprovedByName
			at := a.ApprovedAt
			lv.ApprovedAt = &at
		}
		view.Levels = append(view.Levels, lv)
		if lvl.LevelOrder > view.HighestLevel {
			view.HighestLevel = lvl.LevelOrder
		}
	}

	// Pending level = lowest level that has owners and is not yet approved.
	for _, lv := range view.Levels {
		if !lv.Approved && len(lv.Owners) > 0 {
			view.PendingLevel = lv.Level
			break
		}
	}

	if view.HighestLevel > 0 {
		if a, ok := approvalByLevel[view.HighestLevel]; ok && a.ApprovedBy != "" {
			view.HighestApproved = true
		}
	}

	return view, nil
}

// HighestApproved reports whether the final (highest) level has approved — the
// gate for closing the incident. Returns the approval record for the Final RCA
// comment.
func (s *ApprovalLevelService) HighestApproval(ctx context.Context, incidentID uuid.UUID) (*models.RCALevelApproval, error) {
	var highest models.ApprovalLevel
	if err := s.db.WithContext(ctx).
		Where("incident_id = ?", incidentID).
		Order("level_order DESC").
		First(&highest).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var approval models.RCALevelApproval
	if err := s.db.WithContext(ctx).
		Where("incident_id = ? AND level = ?", incidentID, highest.LevelOrder).
		First(&approval).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &approval, nil
}

// ── Level management (locked once incident is closed) ─────────────────────────

func (s *ApprovalLevelService) ensureOpen(ctx context.Context, incidentID uuid.UUID) error {
	var inc models.Incident
	if err := s.db.WithContext(ctx).Select("current_state").First(&inc, "id = ?", incidentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrIncidentNotFound
		}
		return err
	}
	if strings.EqualFold(inc.CurrentState, "closed") {
		return ErrIncidentClosed
	}
	return nil
}

// AddLevel appends a new highest level and returns its order.
func (s *ApprovalLevelService) AddLevel(ctx context.Context, incidentID uuid.UUID, createdBy string) (int, error) {
	if err := s.ensureOpen(ctx, incidentID); err != nil {
		return 0, err
	}
	var maxOrder int
	if err := s.db.WithContext(ctx).
		Model(&models.ApprovalLevel{}).
		Where("incident_id = ?", incidentID).
		Select("COALESCE(MAX(level_order), 0)").
		Scan(&maxOrder).Error; err != nil {
		return 0, err
	}
	// The current highest level must have at least one owner before a new level
	// can be added — every level needs ≥1 owner and the chain is built bottom-up.
	if maxOrder > 0 {
		var ownerCount int64
		if err := s.db.WithContext(ctx).Model(&models.IncidentStakeholder{}).
			Where("incident_id = ? AND level = ?", incidentID, maxOrder).
			Count(&ownerCount).Error; err != nil {
			return 0, err
		}
		if ownerCount == 0 {
			return 0, ErrPrevLevelEmpty
		}
	}
	next := maxOrder + 1
	lvl := models.ApprovalLevel{
		ID:         uuid.New(),
		IncidentID: incidentID,
		LevelOrder: next,
		CreatedBy:  createdBy,
		CreatedAt:  time.Now().UTC(),
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&lvl).Error; err != nil {
			return err
		}
		// A new (unapproved) highest level means the RCA is no longer finalized.
		return s.syncRCAApprovalStatus(tx, incidentID)
	})
	if err != nil {
		return 0, err
	}
	return next, nil
}

// RemoveLevel removes the highest level, only if it is empty and unapproved.
func (s *ApprovalLevelService) RemoveLevel(ctx context.Context, incidentID uuid.UUID, level int) error {
	if err := s.ensureOpen(ctx, incidentID); err != nil {
		return err
	}
	var maxOrder int
	if err := s.db.WithContext(ctx).
		Model(&models.ApprovalLevel{}).
		Where("incident_id = ?", incidentID).
		Select("COALESCE(MAX(level_order), 0)").
		Scan(&maxOrder).Error; err != nil {
		return err
	}
	if level != maxOrder {
		return ErrLevelNotLast
	}
	var ownerCount int64
	if err := s.db.WithContext(ctx).Model(&models.IncidentStakeholder{}).
		Where("incident_id = ? AND level = ?", incidentID, level).
		Count(&ownerCount).Error; err != nil {
		return err
	}
	if ownerCount > 0 {
		return ErrLevelNotEmpty
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("incident_id = ? AND level_order = ?", incidentID, level).
			Delete(&models.ApprovalLevel{}).Error; err != nil {
			return err
		}
		// Removing the top level may make a now-highest, already-approved level
		// the final authority → re-derive the RCA status.
		return s.syncRCAApprovalStatus(tx, incidentID)
	})
}

// AddOwners adds owners to a level (unique per incident user, by UserID).
func (s *ApprovalLevelService) AddOwners(ctx context.Context, incidentID uuid.UUID, level int, entries []AddStakeholderEntry, addedBy string) ([]OwnerInfo, error) {
	if err := s.ensureOpen(ctx, incidentID); err != nil {
		return nil, err
	}
	// Level must exist.
	var lvl models.ApprovalLevel
	if err := s.db.WithContext(ctx).
		Where("incident_id = ? AND level_order = ?", incidentID, level).
		First(&lvl).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLevelNotFound
		}
		return nil, err
	}

	added := make([]OwnerInfo, 0, len(entries))
	var duplicates int
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, e := range entries {
			var existing models.IncidentStakeholder
			err := tx.Where("incident_id = ? AND user_id = ?", incidentID, e.UserID).First(&existing).Error
			if err == nil {
				duplicates++ // already an owner (in some level) — unique per incident
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			o := models.IncidentStakeholder{
				ID:          uuid.New(),
				IncidentID:  incidentID,
				UserID:      e.UserID,
				DisplayName: e.DisplayName,
				Email:       e.Email,
				Level:       level,
				AddedBy:     addedBy,
				AddedAt:     time.Now().UTC(),
			}
			if err := tx.Create(&o).Error; err != nil {
				return err
			}
			added = append(added, OwnerInfo{UserID: o.UserID, DisplayName: o.DisplayName, Email: o.Email})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// If nothing was added because every requested person is already an owner,
	// surface a clear error instead of silently succeeding.
	if len(added) == 0 && duplicates > 0 {
		return nil, ErrOwnerExists
	}
	return added, nil
}

// RemoveOwner removes an owner from the chain (before close).
func (s *ApprovalLevelService) RemoveOwner(ctx context.Context, incidentID uuid.UUID, userID string) error {
	if err := s.ensureOpen(ctx, incidentID); err != nil {
		return err
	}
	res := s.db.WithContext(ctx).
		Where("incident_id = ? AND user_id = ?", incidentID, userID).
		Delete(&models.IncidentStakeholder{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrStakeholderNotFound
	}
	return nil
}

// MarkEdited flags that the RCA content changed while approvals are in progress,
// so the next intermediate approval posts the full "Edited RCA" Jira comment.
// Per spec, already-approved lower levels are NOT rolled back.
func (s *ApprovalLevelService) MarkEdited(ctx context.Context, incidentID uuid.UUID) error {
	return s.db.WithContext(ctx).
		Model(&models.RCA{}).
		Where("incident_id = ?", incidentID).
		Update("edited_pending", true).Error
}

// ── Approval ──────────────────────────────────────────────────────────────

// ApprovalOutcome carries what the handler needs to enqueue the right Jira job.
type ApprovalOutcome struct {
	Level        int
	IsHighest    bool
	WasEdited    bool // approval of an edited RCA → "Edited RCA" comment
	HasNextLevel bool // a level exists after this one → "Approval Pending" suffix
	ApprovedBy   string
	ApproverName string
}

// ApproveLevel approves a single level after enforcing the sequential gate and
// level-ownership. The approver is identified by oid and/or email.
func (s *ApprovalLevelService) ApproveLevel(ctx context.Context, incidentID uuid.UUID, level int, oid, email, displayName string) (*ApprovalOutcome, error) {
	if err := s.ensureOpen(ctx, incidentID); err != nil {
		return nil, err
	}

	var outcome ApprovalOutcome
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var levels []models.ApprovalLevel
		if err := tx.Where("incident_id = ?", incidentID).Order("level_order ASC").Find(&levels).Error; err != nil {
			return err
		}
		if len(levels) == 0 {
			return ErrLevelNotFound
		}
		highest := levels[len(levels)-1].LevelOrder

		// Target level must exist.
		levelExists := false
		for _, l := range levels {
			if l.LevelOrder == level {
				levelExists = true
				break
			}
		}
		if !levelExists {
			return ErrLevelNotFound
		}

		// Owner check: approver must own THIS level.
		var levelOwners []models.IncidentStakeholder
		if err := tx.Where("incident_id = ? AND level = ?", incidentID, level).Find(&levelOwners).Error; err != nil {
			return err
		}
		if len(levelOwners) == 0 {
			return ErrLevelHasNoOwners
		}
		uid := strings.TrimSpace(oid)
		em := strings.ToLower(strings.TrimSpace(email))
		isOwner := false
		for _, o := range levelOwners {
			if uid != "" && o.UserID == uid {
				isOwner = true
				break
			}
			if em != "" && strings.EqualFold(strings.TrimSpace(o.Email), em) {
				isOwner = true
				break
			}
		}
		if !isOwner {
			return ErrNotLevelOwner
		}

		// Sequential gate: every lower level with owners must be approved first.
		var approvals []models.RCALevelApproval
		if err := tx.Where("incident_id = ?", incidentID).Find(&approvals).Error; err != nil {
			return err
		}
		approved := make(map[int]bool, len(approvals))
		for _, a := range approvals {
			approved[a.Level] = true
		}
		if approved[level] {
			return ErrLevelAlreadyDone
		}
		for _, l := range levels {
			if l.LevelOrder < level && !approved[l.LevelOrder] {
				return ErrLowerLevelsPending
			}
		}

		// RCA must have content.
		var rca models.RCA
		if err := tx.Where("incident_id = ?", incidentID).First(&rca).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRCAEmpty
			}
			return err
		}
		if !rca.HasContent() {
			return ErrRCAEmpty
		}

		now := time.Now().UTC()
		wasEdited := rca.EditedPending

		// Record the level approval.
		rec := models.RCALevelApproval{
			ID:             uuid.New(),
			IncidentID:     incidentID,
			Level:          level,
			ApprovedBy:     email,
			ApprovedByName: displayName,
			ApprovedAt:     now,
			WasEdited:      wasEdited,
		}
		if err := tx.Create(&rec).Error; err != nil {
			return err
		}

		// Consume the edited flag after the first approval that observed it.
		if wasEdited {
			if err := tx.Model(&models.RCA{}).Where("incident_id = ?", incidentID).
				Update("edited_pending", false).Error; err != nil {
				return err
			}
		}

		isHighest := level == highest
		if isHighest {
			// Highest approval finalizes the RCA record; the Final RCA Jira
			// comment is posted later, on incident close. (Status is also kept in
			// sync by syncRCAApprovalStatus when the chain shape changes.)
			if err := tx.Model(&models.RCA{}).Where("incident_id = ?", incidentID).
				Updates(map[string]interface{}{
					"status":           string(models.RCAStatusApproved),
					"approved_by":      email,
					"approved_by_name": displayName,
					"approved_at":      now,
					"updated_at":       now,
				}).Error; err != nil {
				return err
			}
		}

		// Timeline entry.
		label := displayName
		if label == "" {
			label = email
		}
		tl := models.TimelineEntry{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Type:       "rca_level_approved",
			Message:    fmt.Sprintf("RCA level %d approved by %s", level, label),
			Author:     email,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		if err := tx.Create(&tl).Error; err != nil {
			return err
		}

		outcome = ApprovalOutcome{
			Level:        level,
			IsHighest:    isHighest,
			WasEdited:    wasEdited,
			HasNextLevel: level < highest,
			ApprovedBy:   email,
			ApproverName: displayName,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &outcome, nil
}

// syncRCAApprovalStatus re-derives the RCA's approved/draft status from the
// chain so it can never desync when levels are added/removed. The highest level
// determines authority: if it has an approval, the RCA is approved (by that
// approver); otherwise the RCA is reset to draft. No-op when no levels exist
// (the legacy flat-approve path governs status then).
func (s *ApprovalLevelService) syncRCAApprovalStatus(tx *gorm.DB, incidentID uuid.UUID) error {
	var highest int
	if err := tx.Model(&models.ApprovalLevel{}).
		Where("incident_id = ?", incidentID).
		Select("COALESCE(MAX(level_order), 0)").
		Scan(&highest).Error; err != nil {
		return err
	}
	if highest == 0 {
		return nil
	}
	var approval models.RCALevelApproval
	err := tx.Where("incident_id = ? AND level = ?", incidentID, highest).First(&approval).Error
	if err == nil {
		return tx.Model(&models.RCA{}).Where("incident_id = ?", incidentID).
			Updates(map[string]interface{}{
				"status":           string(models.RCAStatusApproved),
				"approved_by":      approval.ApprovedBy,
				"approved_by_name": approval.ApprovedByName,
				"approved_at":      approval.ApprovedAt,
				"updated_at":       time.Now().UTC(),
			}).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Highest level not yet approved (e.g. a new level was added on top of an
		// already-approved chain) → the RCA is no longer finalized.
		return tx.Model(&models.RCA{}).
			Where("incident_id = ? AND status = ?", incidentID, string(models.RCAStatusApproved)).
			Updates(map[string]interface{}{
				"status":           string(models.RCAStatusDraft),
				"approved_by":      "",
				"approved_by_name": "",
				"approved_at":      nil,
				"updated_at":       time.Now().UTC(),
			}).Error
	}
	return err
}

// CreateLevelCommentJob enqueues a Jira comment for an intermediate level
// approval. The worker chooses the body from the metadata.
func (s *ApprovalLevelService) CreateLevelCommentJob(ctx context.Context, incidentID uuid.UUID, out *ApprovalOutcome) error {
	job := models.IntegrationJob{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Type:       "rca.level_approved",
		Provider:   "jira",
		Status:     models.JobPending,
		Metadata: datatypes.JSONMap{
			"level":          out.Level,
			"was_edited":     out.WasEdited,
			"has_next_level": out.HasNextLevel,
			"approved_by":    out.ApprovedBy,
			"approver_name":  out.ApproverName,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return s.db.WithContext(ctx).Create(&job).Error
}

// CreateFinalRCAJob enqueues the "Final RCA" Jira comment, posted on incident close.
func (s *ApprovalLevelService) CreateFinalRCAJob(ctx context.Context, db *gorm.DB, incidentID uuid.UUID) error {
	job := models.IntegrationJob{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Type:       "rca.final_approved",
		Provider:   "jira",
		Status:     models.JobPending,
		Metadata:   datatypes.JSONMap{},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	return db.WithContext(ctx).Create(&job).Error
}

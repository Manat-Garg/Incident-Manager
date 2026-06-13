package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type BridgeParticipantService struct {
	db             *gorm.DB
	pluginRegistry plugins.PluginRegistry
}

func NewBridgeParticipantService(db *gorm.DB, registry plugins.PluginRegistry) *BridgeParticipantService {
	return &BridgeParticipantService{
		db:             db,
		pluginRegistry: registry,
	}
}

type ParticipantEntry struct {
	ID          string
	DisplayName string
	Email       string
}

type ParticipantAddRequest struct {
	Participants []ParticipantEntry
}

type AddResult struct {
	Added   []ParticipantRecord `json:"added"`
	Skipped []SkippedRecord     `json:"skipped"`
	Failed  []FailedRecord      `json:"failed"`
}

type ParticipantRecord struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Source      string `json:"source"`
	SourceID    string `json:"sourceId,omitempty"`
}

type SkippedRecord struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Reason      string `json:"reason"`
}

type FailedRecord struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Error       string `json:"error"`
}

type bridgeParticipant struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Source      string `json:"source"`
	SourceID    string `json:"sourceId,omitempty"`
}

var (
	ErrBridgeNotFound         = errors.New("bridge not found")
	ErrPluginNotConfigured    = errors.New("bridge provider plugin not configured")
	ErrEmailRequired          = errors.New("participant email is required")
	ErrDisplayNameRequired    = errors.New("participant display name is required")
	ErrNoGroupIDs             = errors.New("at least one group ID is required")
	ErrNoParticipants         = errors.New("at least one participant is required")
	ErrDirectoryNotConfigured = errors.New("directory plugin not configured")
)

func (s *BridgeParticipantService) GetBridge(ctx context.Context, bridgeID uuid.UUID) (*models.Bridge, error) {
	var bridge models.Bridge
	if err := s.db.First(&bridge, "id = ?", bridgeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBridgeNotFound
		}
		slog.ErrorContext(ctx, "bridge participant service: get bridge failed", "bridge_id", bridgeID, "error", err)
		return nil, err
	}
	return &bridge, nil
}

func (s *BridgeParticipantService) AddParticipants(ctx context.Context, bridgeID uuid.UUID, entries []ParticipantEntry) (*AddResult, error) {
	start := time.Now()

	if len(entries) == 0 {
		return nil, ErrNoParticipants
	}

	bridge, err := s.GetBridge(ctx, bridgeID)
	if err != nil {
		return nil, err
	}

	plugin, err := s.pluginRegistry.GetBridgePlugin(bridge.Provider)
	if err != nil {
		slog.ErrorContext(ctx, "bridge participant service: plugin not configured",
			"bridge_id", bridgeID, "provider", bridge.Provider, "error", err)
		return nil, ErrPluginNotConfigured
	}

	existingEmails := s.extractExistingEmails(bridge.Metadata)

	deduplicated := s.deduplicateEntries(entries)

	result := &AddResult{
		Added:   []ParticipantRecord{},
		Skipped: []SkippedRecord{},
		Failed:  []FailedRecord{},
	}

	for _, entry := range deduplicated {
		emailLower := strings.ToLower(entry.Email)
		if _, exists := existingEmails[emailLower]; exists {
			result.Skipped = append(result.Skipped, SkippedRecord{
				Email:       entry.Email,
				DisplayName: entry.DisplayName,
				Reason:      "already present in bridge",
			})
			continue
		}

		newMetadata, err := plugin.AddParticipant(ctx, bridge, entry.Email, entry.DisplayName)
		if err != nil {
			slog.ErrorContext(ctx, "bridge participant service: plugin add failed",
				"bridge_id", bridgeID, "email", entry.Email, "error", err)
			result.Failed = append(result.Failed, FailedRecord{
				Email:       entry.Email,
				DisplayName: entry.DisplayName,
				Error:       err.Error(),
			})
			continue
		}

		bridge.Metadata = newMetadata
		existingEmails[emailLower] = struct{}{}

		result.Added = append(result.Added, ParticipantRecord{
			Email:       entry.Email,
			DisplayName: entry.DisplayName,
			Source:      "individual",
		})
	}

	if len(result.Added) > 0 {
		normalized := s.normalizeMetadata(bridge.Metadata, result.Added)
		bridge.Metadata = normalized

		if err := s.db.Save(bridge).Error; err != nil {
			slog.ErrorContext(ctx, "bridge participant service: persist failed", "bridge_id", bridgeID, "error", err)
			return nil, err
		}
	}

	slog.InfoContext(ctx, "bridge participant service: add participants complete",
		"bridge_id", bridgeID, "added", len(result.Added), "skipped", len(result.Skipped),
		"failed", len(result.Failed), "duration_ms", time.Since(start).Milliseconds())

	return result, nil
}

func (s *BridgeParticipantService) AddGroups(ctx context.Context, bridgeID uuid.UUID, directoryGroupIDs []string) (*AddResult, error) {
	start := time.Now()

	if len(directoryGroupIDs) == 0 {
		return nil, ErrNoGroupIDs
	}

	bridge, err := s.GetBridge(ctx, bridgeID)
	if err != nil {
		return nil, err
	}

	plugin, err := s.pluginRegistry.GetBridgePlugin(bridge.Provider)
	if err != nil {
		slog.ErrorContext(ctx, "bridge participant service: plugin not configured",
			"bridge_id", bridgeID, "provider", bridge.Provider, "error", err)
		return nil, ErrPluginNotConfigured
	}

	existingEmails := s.extractExistingEmails(bridge.Metadata)

	records := make([]ParticipantRecord, 0)

	directoryPlugin, err := s.pluginRegistry.GetDirectoryPlugin()
	if err != nil {
		slog.ErrorContext(ctx, "bridge participant service: directory plugin not configured",
			"bridge_id", bridgeID, "error", err)
		return nil, ErrDirectoryNotConfigured
	}

	seenDirectoryMembers := map[string]ParticipantRecord{}
	order := []string{}
	for _, gid := range directoryGroupIDs {
		members, err := directoryPlugin.GetGroupMembers(ctx, gid)
		if err != nil {
			slog.ErrorContext(ctx, "bridge participant service: directory group expansion failed",
				"bridge_id", bridgeID, "group_id", gid, "error", err)
			return nil, err
		}
		for _, member := range members {
			if member.Email == "" {
				continue
			}
			key := strings.ToLower(member.Email)
			if _, exists := seenDirectoryMembers[key]; exists {
				continue
			}
			seenDirectoryMembers[key] = ParticipantRecord{
				Email:       member.Email,
				DisplayName: member.DisplayName,
				Source:      "directory_group",
				SourceID:    gid,
			}
			order = append(order, key)
		}
	}
	for _, key := range order {
		records = append(records, seenDirectoryMembers[key])
	}

	result := &AddResult{
		Added:   []ParticipantRecord{},
		Skipped: []SkippedRecord{},
		Failed:  []FailedRecord{},
	}

	for _, record := range records {
		emailLower := strings.ToLower(record.Email)
		if _, exists := existingEmails[emailLower]; exists {
			result.Skipped = append(result.Skipped, SkippedRecord{
				Email:       record.Email,
				DisplayName: record.DisplayName,
				Reason:      "already present in bridge",
			})
			continue
		}

		newMetadata, err := plugin.AddParticipant(ctx, bridge, record.Email, record.DisplayName)
		if err != nil {
			slog.ErrorContext(ctx, "bridge participant service: plugin add failed",
				"bridge_id", bridgeID, "email", record.Email, "error", err)
			result.Failed = append(result.Failed, FailedRecord{
				Email:       record.Email,
				DisplayName: record.DisplayName,
				Error:       err.Error(),
			})
			continue
		}

		bridge.Metadata = newMetadata
		existingEmails[emailLower] = struct{}{}

		result.Added = append(result.Added, record)
	}

	if len(result.Added) > 0 {
		normalized := s.normalizeMetadata(bridge.Metadata, result.Added)
		bridge.Metadata = normalized

		if err := s.db.Save(bridge).Error; err != nil {
			slog.ErrorContext(ctx, "bridge participant service: persist failed", "bridge_id", bridgeID, "error", err)
			return nil, err
		}
	}

	slog.InfoContext(ctx, "bridge participant service: add groups complete",
		"bridge_id", bridgeID,
		"directory_groups", len(directoryGroupIDs),
		"added", len(result.Added),
		"skipped", len(result.Skipped), "failed", len(result.Failed),
		"duration_ms", time.Since(start).Milliseconds())

	return result, nil
}

func (s *BridgeParticipantService) extractExistingEmails(metadata datatypes.JSONMap) map[string]struct{} {
	emails := map[string]struct{}{}

	if metadata == nil {
		return emails
	}

	if participants, ok := metadata["participants"]; ok {
		if arr, ok := participants.([]interface{}); ok {
			for _, item := range arr {
				switch v := item.(type) {
				case string:
					emails[strings.ToLower(v)] = struct{}{}
				case map[string]interface{}:
					if email, ok := v["email"].(string); ok && email != "" {
						emails[strings.ToLower(email)] = struct{}{}
					}
				case datatypes.JSONMap:
					if email, ok := v["email"].(string); ok && email != "" {
						emails[strings.ToLower(email)] = struct{}{}
					}
				}
			}
		} else if strArr, ok := participants.([]string); ok {
			for _, email := range strArr {
				emails[strings.ToLower(email)] = struct{}{}
			}
		}
	}

	return emails
}

func (s *BridgeParticipantService) deduplicateEntries(entries []ParticipantEntry) []ParticipantEntry {
	seen := map[string]ParticipantEntry{}
	order := []string{}

	for _, e := range entries {
		key := strings.ToLower(e.Email)
		if _, exists := seen[key]; !exists {
			seen[key] = e
			order = append(order, key)
		}
	}

	result := make([]ParticipantEntry, 0, len(order))
	for _, key := range order {
		result = append(result, seen[key])
	}
	return result
}

func (s *BridgeParticipantService) normalizeMetadata(metadata datatypes.JSONMap, added []ParticipantRecord) datatypes.JSONMap {
	if metadata == nil {
		metadata = datatypes.JSONMap{}
	}

	addedEmails := map[string]ParticipantRecord{}
	for _, r := range added {
		addedEmails[strings.ToLower(r.Email)] = r
	}

	var normalized []map[string]interface{}

	if participants, ok := metadata["participants"]; ok {
		if arr, ok := participants.([]interface{}); ok {
			for _, item := range arr {
				switch v := item.(type) {
				case string:
					emailLower := strings.ToLower(v)
					if record, found := addedEmails[emailLower]; found {
						entry := map[string]interface{}{
							"email":       record.Email,
							"displayName": record.DisplayName,
							"source":      record.Source,
						}
						if record.SourceID != "" {
							entry["sourceId"] = record.SourceID
						}
						normalized = append(normalized, entry)
						delete(addedEmails, emailLower)
					} else {
						normalized = append(normalized, map[string]interface{}{
							"email":       v,
							"displayName": "",
							"source":      "legacy",
						})
					}
				case map[string]interface{}:
					normalized = append(normalized, v)
				case datatypes.JSONMap:
					m := map[string]interface{}{}
					for k, val := range v {
						m[k] = val
					}
					normalized = append(normalized, m)
				}
			}
		} else if strArr, ok := participants.([]string); ok {
			for _, email := range strArr {
				emailLower := strings.ToLower(email)
				if record, found := addedEmails[emailLower]; found {
					entry := map[string]interface{}{
						"email":       record.Email,
						"displayName": record.DisplayName,
						"source":      record.Source,
					}
					if record.SourceID != "" {
						entry["sourceId"] = record.SourceID
					}
					normalized = append(normalized, entry)
					delete(addedEmails, emailLower)
				} else {
					normalized = append(normalized, map[string]interface{}{
						"email":       email,
						"displayName": "",
						"source":      "legacy",
					})
				}
			}
		}
	}

	for _, record := range addedEmails {
		entry := map[string]interface{}{
			"email":       record.Email,
			"displayName": record.DisplayName,
			"source":      record.Source,
		}
		if record.SourceID != "" {
			entry["sourceId"] = record.SourceID
		}
		normalized = append(normalized, entry)
	}

	metadata["participants"] = normalized
	return metadata
}

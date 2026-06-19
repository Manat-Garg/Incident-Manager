package csoseed

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ImportOptions controls the import behavior.
type ImportOptions struct {
	Mode          string // validate | import | reimport
	DryRun        bool
	Strict        bool
	DemoMode      bool
	Limit         int
	JiraBaseURL   string
	ImportBotUUID uuid.UUID
	BatchID       string
	CommentsLimit int
}

func withImportBotUUID(opts ImportOptions) ImportOptions {
	if opts.ImportBotUUID == uuid.Nil {
		opts.ImportBotUUID = uuid.NewSHA1(uuid.NameSpaceURL, []byte("sprinklr-im/cso_seed/import-bot"))
	}
	return opts
}

// ImportSummary holds the aggregate result of an import run.
type ImportSummary struct {
	BatchID             string `json:"batch_id"`
	Mode                string `json:"mode"`
	DryRun              bool   `json:"dry_run"`
	TotalRows           int    `json:"total_rows"`
	Processed           int    `json:"processed"`
	Created             int    `json:"created"`
	Updated             int    `json:"updated"`
	SkippedExisting     int    `json:"skipped_existing"`
	Failed              int    `json:"failed"`
	Warnings            int    `json:"warnings"`
	IncidentsCreated    int    `json:"incidents_created"`
	TicketsCreated      int    `json:"tickets_created"`
	StateTimingsCreated int    `json:"state_timings_created"`

	RCAsCreated            int `json:"rcas_created"`
	StakeholdersCreated    int `json:"stakeholders_created"`
	ImportantURLsCreated   int `json:"important_urls_created"`
	BridgesCreated         int `json:"bridges_created"`
	TimelineEntriesCreated int `json:"timeline_entries_created"`
	ActionItemsCreated     int `json:"action_items_created"`
	ActionItemsUpdated     int `json:"action_items_updated"`
	ActionItemsSkipped     int `json:"action_items_skipped"`
}

// RowResult tracks the outcome for a single CSV row.
type RowResult struct {
	RowNumber         int      `json:"row_number"`
	IssueKey          string   `json:"issue_key"`
	Result            string   `json:"result"` // success | skipped | failed
	Warnings          []string `json:"warnings"`
	Errors            []string `json:"errors"`
	CreatedIncidentID *string  `json:"created_incident_id,omitempty"`
	DisplayID         string   `json:"display_id,omitempty"`

	TicketsCreated         int `json:"-"`
	StateTimingsCreated    int `json:"-"`
	RCAsCreated            int `json:"-"`
	StakeholdersCreated    int `json:"-"`
	ImportantURLsCreated   int `json:"-"`
	BridgesCreated         int `json:"-"`
	TimelineEntriesCreated int `json:"-"`
	ActionItemsCreated     int `json:"-"`
	ActionItemsUpdated     int `json:"-"`
	ActionItemsSkipped     int `json:"-"`
}

type classifiedRow struct {
	RowNumber int
	Row       map[string]string
}

// Import reads the CSV and processes each row as a parent incident.
func Import(db *gorm.DB, csvPath string, opts ImportOptions) (*ImportSummary, error) {
	opts = withImportBotUUID(opts)

	f, err := os.Open(csvPath)
	if err != nil {
		return nil, fmt.Errorf("open csv: %w", err)
	}
	defer f.Close()

	rows, err := readCSV(f)
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}

	if opts.BatchID == "" {
		opts.BatchID = uuid.New().String()
	}

	summary := &ImportSummary{
		BatchID:   opts.BatchID,
		Mode:      opts.Mode,
		DryRun:    opts.DryRun,
		TotalRows: len(rows),
	}

	mapOpts := MapOptions{
		JiraBaseURL:   opts.JiraBaseURL,
		ImportBotUUID: opts.ImportBotUUID,
		BatchID:       opts.BatchID,
		DemoMode:      opts.DemoMode,
		Strict:        opts.Strict,
		CommentsLimit: opts.CommentsLimit,
	}

	var results []RowResult
	var parentRows []classifiedRow
	var subtaskRows []classifiedRow

	for i, row := range rows {
		if opts.Limit > 0 && i >= opts.Limit {
			break
		}
		item := classifiedRow{RowNumber: i + 2, Row: row}
		if isSubtaskRow(row) {
			subtaskRows = append(subtaskRows, item)
		} else {
			parentRows = append(parentRows, item)
		}
	}

	parentIncidentIDs := make(map[string]uuid.UUID)
	for _, item := range parentRows {
		res := processRow(db, item.RowNumber, item.Row, opts, mapOpts)
		results = append(results, res)
		summary.Processed++
		applyRowResult(summary, res, opts)
		if res.Result == "success" && res.CreatedIncidentID != nil {
			if id, err := uuid.Parse(*res.CreatedIncidentID); err == nil {
				parentIncidentIDs[res.IssueKey] = id
			}
		}
		if (opts.Mode == "validate" || opts.DryRun) && res.Result == "success" {
			parentIncidentIDs[res.IssueKey] = uuid.Nil
		}
	}

	for _, item := range subtaskRows {
		res := processSubtaskRow(db, item.RowNumber, item.Row, opts, parentIncidentIDs)
		results = append(results, res)
		summary.Processed++
		applyRowResult(summary, res, opts)
	}

	printSummary(summary)
	return summary, nil
}

func applyRowResult(summary *ImportSummary, res RowResult, opts ImportOptions) {
	summary.Warnings += len(res.Warnings)
	switch res.Result {
	case "success":
		if res.ActionItemsUpdated > 0 {
			summary.Updated += res.ActionItemsUpdated
		}
		if res.ActionItemsCreated > 0 {
			summary.Created += res.ActionItemsCreated
		}
		if res.TicketsCreated > 0 || res.StateTimingsCreated > 0 || res.CreatedIncidentID != nil {
			if opts.Mode == "reimport" && res.DisplayID != "" {
				summary.Updated++
			} else {
				summary.Created++
				summary.IncidentsCreated++
			}
		}
		summary.TicketsCreated += res.TicketsCreated
		summary.StateTimingsCreated += res.StateTimingsCreated
		summary.RCAsCreated += res.RCAsCreated
		summary.StakeholdersCreated += res.StakeholdersCreated
		summary.ImportantURLsCreated += res.ImportantURLsCreated
		summary.BridgesCreated += res.BridgesCreated
		summary.TimelineEntriesCreated += res.TimelineEntriesCreated
		summary.ActionItemsCreated += res.ActionItemsCreated
		summary.ActionItemsUpdated += res.ActionItemsUpdated
		summary.ActionItemsSkipped += res.ActionItemsSkipped
	case "skipped":
		summary.SkippedExisting++
		summary.ActionItemsSkipped += res.ActionItemsSkipped
	case "failed":
		summary.Failed++
	}
}

func processRow(db *gorm.DB, rowNum int, row map[string]string, opts ImportOptions, mapOpts MapOptions) RowResult {
	opts = withImportBotUUID(opts)
	mapOpts.ImportBotUUID = opts.ImportBotUUID
	res := RowResult{RowNumber: rowNum}

	issueKey := getFirst(row, "Issue key", "issue_key", "issuekey", "key")
	res.IssueKey = issueKey
	if issueKey == "" {
		res.Result = "failed"
		res.Errors = append(res.Errors, "parent row missing issue key")
		return res
	}
	if getFirst(row, "Summary") == "" {
		res.Result = "failed"
		res.Errors = append(res.Errors, "parent row missing summary")
		return res
	}
	if getFirst(row, "Created", "Issue Created", "Created Date") == "" {
		res.Result = "failed"
		res.Errors = append(res.Errors, "parent row missing created timestamp")
		return res
	}

	mapped, warnings, errs := mapRow(row, mapOpts)
	res.Warnings = warnings
	res.Errors = errs

	if len(errs) > 0 {
		res.Result = "failed"
		return res
	}
	if mapped == nil {
		res.Result = "failed"
		res.Errors = append(res.Errors, "unknown mapping failure")
		return res
	}

	checksum := rowChecksum(row)

	if opts.Mode == "validate" || opts.DryRun {
		res.Result = "success"
		res.DisplayID = mapped.IssueKey
		return res
	}

	// DB transaction per incident
	tx := db.Begin()
	if tx.Error != nil {
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("begin tx: %v", tx.Error))
		return res
	}

	existingIncident, existingTicket, err := findExistingIncident(tx, issueKey)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("find existing: %v", err))
		return res
	}

	if opts.Mode == "import" && existingIncident != nil {
		tx.Rollback()
		res.Result = "skipped"
		return res
	}

	incident, err := upsertIncident(tx, mapped, existingIncident, opts, checksum)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("upsert incident: %v", err))
		return res
	}

	res.CreatedIncidentID = strPtr(incident.ID.String())
	res.DisplayID = incident.DisplayID

	if err := upsertTicket(tx, incident.ID, mapped, opts, existingTicket); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("upsert ticket: %v", err))
		return res
	}

	if opts.Mode == "reimport" && existingIncident != nil {
		if err := deleteImportOwnedChildren(tx, incident.ID); err != nil {
			tx.Rollback()
			res.Result = "failed"
			res.Errors = append(res.Errors, fmt.Sprintf("delete children: %v", err))
			return res
		}
	}

	ownedIDs := newImportOwnedChildIDs(opts.BatchID)

	stateTimingIDs, err := createStateTimings(tx, incident.ID, mapped)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create state timings: %v", err))
		return res
	}
	ownedIDs.StateTimingIDs = stateTimingIDs

	timelineEntryIDs, err := createTimelineEntries(tx, incident.ID, mapped, opts)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create timeline entries: %v", err))
		return res
	}
	ownedIDs.TimelineEntryIDs = timelineEntryIDs

	rcaIDs, err := createRCA(tx, incident.ID, mapped)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create rca: %v", err))
		return res
	}
	ownedIDs.RCAIDs = rcaIDs

	stakeholderIDs, err := createStakeholders(tx, incident.ID, mapped, opts)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create stakeholders: %v", err))
		return res
	}
	ownedIDs.StakeholderIDs = stakeholderIDs

	importantURLIDs, err := createImportantURLs(tx, incident.ID, mapped)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create important urls: %v", err))
		return res
	}
	ownedIDs.ImportantURLIDs = importantURLIDs

	bridgeIDs, err := createBridges(tx, incident.ID, mapped, opts)
	if err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create bridges: %v", err))
		return res
	}
	ownedIDs.BridgeIDs = bridgeIDs

	if err := saveImportOwnedChildIDs(tx, incident.ID, ownedIDs); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("save import ownership: %v", err))
		return res
	}

	if err := tx.Commit().Error; err != nil {
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("commit tx: %v", err))
		return res
	}

	res.TicketsCreated = 1
	res.StateTimingsCreated = len(mapped.StateTimings)
	if mapped.RCA != nil {
		res.RCAsCreated = 1
	}
	res.StakeholdersCreated = len(mapped.Stakeholders)
	res.ImportantURLsCreated = len(mapped.URLs)
	res.BridgesCreated = len(mapped.Bridges)
	res.TimelineEntriesCreated = len(mapped.TimelineEntries)

	res.Result = "success"
	return res
}

func isSubtaskRow(row map[string]string) bool {
	issueType := strings.ToLower(strings.TrimSpace(getFirst(row, "Issue Type")))
	switch issueType {
	case "sub-task", "subtask", "sub task":
		return true
	}
	return strings.TrimSpace(getFirst(row, "Parent key")) != ""
}

func processSubtaskRow(db *gorm.DB, rowNum int, row map[string]string, opts ImportOptions, parentIncidentIDs map[string]uuid.UUID) RowResult {
	opts = withImportBotUUID(opts)
	res := RowResult{
		RowNumber: rowNum,
		IssueKey:  getFirst(row, "Issue key", "issue_key", "issuekey", "key"),
	}

	parentKey := getFirst(row, "Parent key")
	if parentKey == "" {
		res.Result = "skipped"
		res.Warnings = append(res.Warnings, "subtask missing parent key")
		return res
	}
	if res.IssueKey == "" {
		res.Result = "failed"
		res.Errors = append(res.Errors, "subtask missing issue key")
		return res
	}
	if getFirst(row, "Summary") == "" {
		res.Result = "failed"
		res.Errors = append(res.Errors, "subtask missing summary")
		return res
	}

	incidentID, ok := parentIncidentIDs[parentKey]
	if !ok && opts.Mode != "validate" && !opts.DryRun {
		incident, err := findIncidentByJiraTicket(db, parentKey)
		if err != nil {
			res.Result = "failed"
			res.Errors = append(res.Errors, fmt.Sprintf("find parent incident: %v", err))
			return res
		}
		if incident != nil {
			incidentID = incident.ID
			ok = true
		}
	}
	if !ok {
		res.Result = "skipped"
		res.Warnings = append(res.Warnings, fmt.Sprintf("parent incident not found for subtask parent key %s", parentKey))
		return res
	}

	if opts.Mode == "validate" || opts.DryRun {
		res.Result = "success"
		res.DisplayID = parentKey
		res.ActionItemsCreated = 1
		return res
	}

	created, updated, skipped, err := upsertActionItem(db, incidentID, row, opts)
	if err != nil {
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("upsert action item: %v", err))
		return res
	}
	res.Result = "success"
	res.DisplayID = parentKey
	if created {
		res.ActionItemsCreated = 1
	}
	if updated {
		res.ActionItemsUpdated = 1
	}
	if skipped {
		res.ActionItemsSkipped = 1
	}
	return res
}

func findIncidentByJiraTicket(db *gorm.DB, issueKey string) (*models.Incident, error) {
	var ticket models.Ticket
	if err := db.Where("plugin_name = ? AND external_id = ?", "jira", issueKey).First(&ticket).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	var incident models.Incident
	if err := db.First(&incident, "id = ?", ticket.IncidentID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &incident, nil
}

func upsertActionItem(db *gorm.DB, incidentID uuid.UUID, row map[string]string, opts ImportOptions) (bool, bool, bool, error) {
	opts = withImportBotUUID(opts)
	issueKey := getFirst(row, "Issue key", "issue_key", "issuekey", "key")
	externalTicketURL := buildJiraURL(opts.JiraBaseURL, issueKey)
	actionItem := models.ActionItem{
		ID:                uuid.New(),
		IncidentID:        incidentID,
		Title:             getFirst(row, "Summary"),
		Description:       getFirst(row, "Description"),
		Assignee:          getFirst(row, "Assignee Email", "Assignee email", "Assignee"),
		Status:            normalizeActionItemStatus(getFirst(row, "Status")),
		DueDate:           parseOptionalTimestamp(getFirst(row, "Due date", "Due Date")),
		ExternalTicketID:  strPtr(issueKey),
		ExternalTicketURL: strPtr(externalTicketURL),
		CreatedBy:         opts.ImportBotUUID,
		UpdatedBy:         opts.ImportBotUUID,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}
	if actionItem.ExternalTicketURL != nil && *actionItem.ExternalTicketURL == "" {
		actionItem.ExternalTicketURL = nil
	}
	if createdAt := parseOptionalTimestamp(getFirst(row, "Created", "Issue Created", "Created Date")); createdAt != nil {
		actionItem.CreatedAt = *createdAt
	}
	if updatedAt := parseOptionalTimestamp(getFirst(row, "Updated", "Issue Updated", "Updated Date")); updatedAt != nil {
		actionItem.UpdatedAt = *updatedAt
	}

	var existing models.ActionItem
	err := db.Where("incident_id = ? AND external_ticket_id = ?", incidentID, issueKey).First(&existing).Error
	if err == nil {
		if opts.Mode != "reimport" {
			return false, false, true, nil
		}
		updates := map[string]interface{}{
			"title":               actionItem.Title,
			"description":         actionItem.Description,
			"assignee":            actionItem.Assignee,
			"status":              actionItem.Status,
			"due_date":            actionItem.DueDate,
			"external_ticket_url": actionItem.ExternalTicketURL,
			"updated_by":          opts.ImportBotUUID,
			"updated_at":          actionItem.UpdatedAt,
		}
		return false, true, false, db.Model(&existing).Updates(updates).Error
	}
	if err != gorm.ErrRecordNotFound {
		return false, false, false, err
	}
	return true, false, false, db.Create(&actionItem).Error
}

func normalizeActionItemStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "open", "new", "to do", "todo", "backlog":
		return string(models.ActionItemOpen)
	case "in progress", "active", "working", "investigating":
		return string(models.ActionItemInProgress)
	case "done", "resolved", "closed", "fixed", "complete", "completed":
		return string(models.ActionItemDone)
	case "cancelled", "canceled", "duplicate", "won't do", "wont do", "won't fix", "wont fix":
		return string(models.ActionItemCancelled)
	default:
		return string(models.ActionItemOpen)
	}
}

func parseOptionalTimestamp(value string) *time.Time {
	if t, err := parseTimestamp(value); err == nil {
		return t
	}
	return nil
}

func findExistingIncident(db *gorm.DB, issueKey string) (*models.Incident, *models.Ticket, error) {
	var ticket models.Ticket
	if err := db.Where("plugin_name = ? AND external_id = ?", "jira", issueKey).First(&ticket).Error; err == nil {
		var incident models.Incident
		if err := db.First(&incident, "id = ?", ticket.IncidentID).Error; err == nil {
			return &incident, &ticket, nil
		}
	}

	var incident models.Incident
	if err := db.Where("metadata->>'source_issue_key' = ?", issueKey).First(&incident).Error; err == nil {
		return &incident, nil, nil
	}

	return nil, nil, nil
}

func upsertIncident(db *gorm.DB, m *MappedRow, existing *models.Incident, opts ImportOptions, checksum string) (*models.Incident, error) {
	if err := validateExtendedDetails(m.ExtendedDetails); err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}

	now := time.Now().UTC()

	meta := datatypes.JSONMap{
		"source_issue_key":  m.IssueKey,
		"source_resolution": m.State,
		"import_batch_id":   opts.BatchID,
		"import_checksum":   checksum,
		"imported_at":       now.Format(time.RFC3339),
		"extended_details":  m.ExtendedDetails,
	}
	if existing != nil {
		preserveImportOwnedChildIDs(meta, existing.Metadata)
	}

	stateTimingsJSON := make(map[string]interface{})
	for _, st := range m.StateTimings {
		stateTimingsJSON[st.State] = st.EnteredAt.Format(time.RFC3339)
	}

	createdBy := opts.ImportBotUUID
	if existing != nil {
		createdBy = existing.CreatedBy
	}

	if existing != nil && opts.Mode == "reimport" {
		updates := map[string]interface{}{
			"title":         m.Title,
			"description":   m.Description,
			"severity":      m.Severity,
			"current_state": m.State,
			"service":       m.Service,
			"team":          m.Team,
			"updated_at":    now,
			"metadata":      meta,
			"state_timings": datatypes.JSONMap(stateTimingsJSON),
		}
		if err := db.Model(existing).Updates(updates).Error; err != nil {
			return nil, err
		}
		return existing, nil
	}

	incident := &models.Incident{
		ID:           uuid.New(),
		DisplayID:    m.IssueKey,
		Title:        m.Title,
		Description:  m.Description,
		Severity:     m.Severity,
		CurrentState: m.State,
		WorkflowName: "sprinklr_default",
		Service:      m.Service,
		Team:         m.Team,
		Metadata:     meta,
		StateTimings: datatypes.JSONMap(stateTimingsJSON),
		CreatedBy:    createdBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if m.CreatedAt != nil {
		incident.CreatedAt = *m.CreatedAt
	}
	if m.UpdatedAt != nil {
		incident.UpdatedAt = *m.UpdatedAt
	}

	if err := db.Create(incident).Error; err != nil {
		return nil, err
	}
	return incident, nil
}

func upsertTicket(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions, existing *models.Ticket) error {
	if existing != nil && opts.Mode == "reimport" {
		return db.Model(existing).Updates(map[string]interface{}{
			"external_url": m.ExternalTicketURL,
			"updated_at":   time.Now().UTC(),
		}).Error
	}

	ticket := models.Ticket{
		ID:          uuid.New(),
		IncidentID:  incidentID,
		PluginName:  "jira",
		ExternalID:  m.IssueKey,
		ExternalURL: m.ExternalTicketURL,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	if m.CreatedAt != nil {
		ticket.CreatedAt = *m.CreatedAt
	}
	if m.UpdatedAt != nil {
		ticket.UpdatedAt = *m.UpdatedAt
	}
	return db.Create(&ticket).Error
}

func deleteImportOwnedChildren(db *gorm.DB, incidentID uuid.UUID) error {
	ownedIDs, err := loadImportOwnedChildIDs(db, incidentID)
	if err != nil {
		return err
	}
	if err := deleteByIDs(db, incidentID, &models.StateTiming{}, ownedIDs.StateTimingIDs); err != nil {
		return err
	}
	if err := deleteByIDs(db, incidentID, &models.TimelineEntry{}, ownedIDs.TimelineEntryIDs); err != nil {
		return err
	}
	if err := deleteByIDs(db, incidentID, &models.RCA{}, ownedIDs.RCAIDs); err != nil {
		return err
	}
	if err := deleteByIDs(db, incidentID, &models.IncidentStakeholder{}, ownedIDs.StakeholderIDs); err != nil {
		return err
	}
	if err := deleteByIDs(db, incidentID, &models.ImportantURL{}, ownedIDs.ImportantURLIDs); err != nil {
		return err
	}
	if err := deleteByIDs(db, incidentID, &models.Bridge{}, ownedIDs.BridgeIDs); err != nil {
		return err
	}
	return nil
}

func importOwnedMetadata(opts ImportOptions, issueKey string) datatypes.JSONMap {
	return datatypes.JSONMap{
		"import_owned":     true,
		"import_batch_id":  opts.BatchID,
		"source_issue_key": issueKey,
	}
}

const importOwnedChildrenMetadataKey = "cso_seed_import_owned_children"

type importOwnedChildIDs struct {
	BatchID          string   `json:"import_batch_id"`
	StateTimingIDs   []string `json:"state_timing_ids"`
	TimelineEntryIDs []string `json:"timeline_entry_ids"`
	RCAIDs           []string `json:"rca_ids"`
	StakeholderIDs   []string `json:"stakeholder_ids"`
	ImportantURLIDs  []string `json:"important_url_ids"`
	BridgeIDs        []string `json:"bridge_ids"`
}

func newImportOwnedChildIDs(batchID string) importOwnedChildIDs {
	return importOwnedChildIDs{BatchID: batchID}
}

func preserveImportOwnedChildIDs(next, previous datatypes.JSONMap) {
	if previous == nil {
		return
	}
	if owned, ok := previous[importOwnedChildrenMetadataKey]; ok {
		next[importOwnedChildrenMetadataKey] = owned
	}
}

func loadImportOwnedChildIDs(db *gorm.DB, incidentID uuid.UUID) (importOwnedChildIDs, error) {
	var incident models.Incident
	if err := db.Select("metadata").First(&incident, "id = ?", incidentID).Error; err != nil {
		return importOwnedChildIDs{}, err
	}
	return parseImportOwnedChildIDs(incident.Metadata[importOwnedChildrenMetadataKey]), nil
}

func parseImportOwnedChildIDs(raw interface{}) importOwnedChildIDs {
	var owned importOwnedChildIDs
	b, err := json.Marshal(raw)
	if err != nil {
		return owned
	}
	if err := json.Unmarshal(b, &owned); err != nil {
		return importOwnedChildIDs{}
	}
	return owned
}

func saveImportOwnedChildIDs(db *gorm.DB, incidentID uuid.UUID, owned importOwnedChildIDs) error {
	var incident models.Incident
	if err := db.Select("metadata").First(&incident, "id = ?", incidentID).Error; err != nil {
		return err
	}
	meta := incident.Metadata
	if meta == nil {
		meta = datatypes.JSONMap{}
	}
	meta[importOwnedChildrenMetadataKey] = owned
	return db.Model(&models.Incident{}).Where("id = ?", incidentID).Update("metadata", meta).Error
}

func deleteByIDs(db *gorm.DB, incidentID uuid.UUID, model interface{}, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return db.Where("incident_id = ? AND id IN ?", incidentID, ids).Delete(model).Error
}

func createStateTimings(db *gorm.DB, incidentID uuid.UUID, m *MappedRow) ([]string, error) {
	var ids []string
	for i, st := range m.StateTimings {
		var exitedAt *time.Time
		var durationSecs *float64
		if i+1 < len(m.StateTimings) {
			next := m.StateTimings[i+1].EnteredAt
			exitedAt = &next
			d := next.Sub(st.EnteredAt).Seconds()
			durationSecs = &d
		}
		record := models.StateTiming{
			ID:              uuid.New(),
			IncidentID:      incidentID,
			State:           st.State,
			EnteredAt:       st.EnteredAt,
			ExitedAt:        exitedAt,
			DurationSeconds: durationSecs,
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		}
		if err := db.Create(&record).Error; err != nil {
			return nil, err
		}
		ids = append(ids, record.ID.String())
	}
	return ids, nil
}

func createTimelineEntries(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) ([]string, error) {
	var ids []string
	for _, te := range m.TimelineEntries {
		record := models.TimelineEntry{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Type:       te.Type,
			Message:    te.Message,
			CreatedAt:  te.CreatedAt,
			UpdatedAt:  te.CreatedAt,
			Metadata:   importOwnedMetadata(opts, m.IssueKey),
		}
		if err := db.Create(&record).Error; err != nil {
			return nil, err
		}
		ids = append(ids, record.ID.String())
	}
	return ids, nil
}

func createRCA(db *gorm.DB, incidentID uuid.UUID, m *MappedRow) ([]string, error) {
	if m.RCA == nil {
		return nil, nil
	}
	var existing models.RCA
	if err := db.First(&existing, "incident_id = ?", incidentID).Error; err == nil {
		return nil, nil
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	content := map[string]interface{}{
		"summary":             m.RCA.Summary,
		"root_cause":          m.RCA.RootCause,
		"mitigation":          m.RCA.Mitigation,
		"prevention":          m.RCA.Prevention,
		"external_facing_rca": m.RCA.ExternalFacingRCA,
	}
	record := models.RCA{
		ID:         uuid.New(),
		IncidentID: incidentID,
		Content:    datatypes.JSONMap(content),
		Status:     m.RCA.Status,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	if err := db.Create(&record).Error; err != nil {
		return nil, err
	}
	return []string{record.ID.String()}, nil
}

func createStakeholders(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) ([]string, error) {
	var ids []string
	for _, s := range m.Stakeholders {
		var existing models.IncidentStakeholder
		err := db.First(&existing, "incident_id = ? AND user_id = ?", incidentID, s.UserID).Error
		if err == nil {
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		record := models.IncidentStakeholder{
			ID:          uuid.New(),
			IncidentID:  incidentID,
			UserID:      s.UserID,
			DisplayName: s.DisplayName,
			Email:       s.Email,
			AddedBy:     opts.ImportBotUUID.String(),
			AddedAt:     time.Now().UTC(),
		}
		if err := db.Create(&record).Error; err != nil {
			return nil, err
		}
		ids = append(ids, record.ID.String())
	}
	return ids, nil
}

func createImportantURLs(db *gorm.DB, incidentID uuid.UUID, m *MappedRow) ([]string, error) {
	var ids []string
	for _, u := range m.URLs {
		record := models.ImportantURL{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Title:      u.Title,
			URL:        u.URL,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := db.Create(&record).Error; err != nil {
			return nil, err
		}
		ids = append(ids, record.ID.String())
	}
	return ids, nil
}

func createBridges(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) ([]string, error) {
	var ids []string
	for _, b := range m.Bridges {
		record := models.Bridge{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Provider:   b.Provider,
			ExternalID: b.ExternalID,
			URL:        b.URL,
			Metadata:   importOwnedMetadata(opts, m.IssueKey),
			CreatedAt:  time.Now().UTC(),
		}
		if err := db.Create(&record).Error; err != nil {
			return nil, err
		}
		ids = append(ids, record.ID.String())
	}
	return ids, nil
}

func printSummary(s *ImportSummary) {
	b, _ := json.MarshalIndent(s, "", "  ")
	fmt.Println(string(b))
}

func strPtr(s string) *string {
	return &s
}

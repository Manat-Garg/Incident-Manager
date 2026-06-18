package importcso

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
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

// ImportSummary holds the aggregate result of an import run.
type ImportSummary struct {
	BatchID                string `json:"batch_id"`
	Mode                   string `json:"mode"`
	DryRun                 bool   `json:"dry_run"`
	TotalRows              int    `json:"total_rows"`
	Processed              int    `json:"processed"`
	Created                int    `json:"created"`
	Updated                int    `json:"updated"`
	SkippedExisting        int    `json:"skipped_existing"`
	Failed                 int    `json:"failed"`
	Warnings               int    `json:"warnings"`
	IncidentsCreated       int    `json:"incidents_created"`
	TicketsCreated         int    `json:"tickets_created"`
	StateTimingsCreated    int    `json:"state_timings_created"`

	RCAsCreated            int    `json:"rcas_created"`
	StakeholdersCreated    int    `json:"stakeholders_created"`
	ImportantURLsCreated   int    `json:"important_urls_created"`
	BridgesCreated         int    `json:"bridges_created"`
	TimelineEntriesCreated int    `json:"timeline_entries_created"`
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

	TicketsCreated         int `json:"_"`
	StateTimingsCreated    int `json:"_"`
	RCAsCreated            int `json:"_"`
	StakeholdersCreated    int `json:"_"`
	ImportantURLsCreated   int `json:"_"`
	BridgesCreated         int `json:"_"`
	TimelineEntriesCreated int `json:"_"`
}

// Import reads the CSV and processes each row as a parent incident.
func Import(db *gorm.DB, csvPath string, opts ImportOptions) (*ImportSummary, error) {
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

	for i, row := range rows {
		if opts.Limit > 0 && i >= opts.Limit {
			break
		}

		res := processRow(db, i+2, row, opts, mapOpts)
		results = append(results, res)
		summary.Processed++
		summary.Warnings += len(res.Warnings)

		switch res.Result {
		case "success":
			if opts.Mode == "reimport" && res.DisplayID != "" {
				summary.Updated++
			} else {
				summary.Created++
				summary.IncidentsCreated++
			}
			summary.TicketsCreated += res.TicketsCreated
			summary.StateTimingsCreated += res.StateTimingsCreated
			summary.RCAsCreated += res.RCAsCreated
			summary.StakeholdersCreated += res.StakeholdersCreated
			summary.ImportantURLsCreated += res.ImportantURLsCreated
			summary.BridgesCreated += res.BridgesCreated
			summary.TimelineEntriesCreated += res.TimelineEntriesCreated
		case "skipped":
			summary.SkippedExisting++
		case "failed":
			summary.Failed++
		}
	}

	if !opts.DryRun {
		if err := writeErrorLog(opts.BatchID, results); err != nil {
			log.Printf("warning: failed to write error log: %v", err)
		}
	}

	printSummary(summary)
	return summary, nil
}

func processRow(db *gorm.DB, rowNum int, row map[string]string, opts ImportOptions, mapOpts MapOptions) RowResult {
	res := RowResult{RowNumber: rowNum}

	issueKey := getFirst(row, "Issue key", "issue_key", "issuekey", "key")
	res.IssueKey = issueKey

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

	if err := createStateTimings(tx, incident.ID, mapped, opts); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create state timings: %v", err))
		return res
	}

	if err := createTimelineEntries(tx, incident.ID, mapped, opts); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create timeline entries: %v", err))
		return res
	}

	if err := createRCA(tx, incident.ID, mapped, opts); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create rca: %v", err))
		return res
	}

	if err := createStakeholders(tx, incident.ID, mapped, opts); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create stakeholders: %v", err))
		return res
	}

	if err := createImportantURLs(tx, incident.ID, mapped, opts); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create important urls: %v", err))
		return res
	}

	if err := createBridges(tx, incident.ID, mapped, opts); err != nil {
		tx.Rollback()
		res.Result = "failed"
		res.Errors = append(res.Errors, fmt.Sprintf("create bridges: %v", err))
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
	if err := db.Where("incident_id = ?", incidentID).Delete(&models.StateTiming{}).Error; err != nil {
		return err
	}
	if err := db.Where("incident_id = ? AND metadata->>'import_owned' = 'true'", incidentID).Delete(&models.TimelineEntry{}).Error; err != nil {
		return err
	}
	if err := db.Where("incident_id = ?", incidentID).Delete(&models.RCA{}).Error; err != nil {
		return err
	}
	if err := db.Where("incident_id = ?", incidentID).Delete(&models.IncidentStakeholder{}).Error; err != nil {
		return err
	}
	if err := db.Where("incident_id = ?", incidentID).Delete(&models.ImportantURL{}).Error; err != nil {
		return err
	}
	if err := db.Where("incident_id = ?", incidentID).Delete(&models.Bridge{}).Error; err != nil {
		return err
	}
	return nil
}

func createStateTimings(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) error {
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
			return err
		}
	}
	return nil
}

func createTimelineEntries(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) error {
	for _, te := range m.TimelineEntries {
		record := models.TimelineEntry{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Type:       te.Type,
			Message:    te.Message,
			CreatedAt:  te.CreatedAt,
			UpdatedAt:  te.CreatedAt,
			Metadata:   datatypes.JSONMap{"import_owned": true},
		}
		if err := db.Create(&record).Error; err != nil {
			return err
		}
	}
	return nil
}

func createRCA(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) error {
	if m.RCA == nil {
		return nil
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
	return db.Create(&record).Error
}

func createStakeholders(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) error {
	for _, s := range m.Stakeholders {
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
			return err
		}
	}
	return nil
}

func createImportantURLs(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) error {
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
			return err
		}
	}
	return nil
}

func createBridges(db *gorm.DB, incidentID uuid.UUID, m *MappedRow, opts ImportOptions) error {
	for _, b := range m.Bridges {
		record := models.Bridge{
			ID:         uuid.New(),
			IncidentID: incidentID,
			Provider:   b.Provider,
			ExternalID: b.ExternalID,
			URL:        b.URL,
			Metadata:   datatypes.JSONMap{},
			CreatedAt:  time.Now().UTC(),
		}
		if err := db.Create(&record).Error; err != nil {
			return err
		}
	}
	return nil
}

func writeErrorLog(batchID string, results []RowResult) error {
	f, err := os.Create(fmt.Sprintf("import_errors_%s.jsonl", batchID))
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	for _, res := range results {
		if res.Result == "failed" || len(res.Errors) > 0 {
			if err := enc.Encode(res); err != nil {
				return err
			}
		}
	}
	return nil
}

func printSummary(s *ImportSummary) {
	b, _ := json.MarshalIndent(s, "", "  ")
	fmt.Println(string(b))
}

func strPtr(s string) *string {
	return &s
}

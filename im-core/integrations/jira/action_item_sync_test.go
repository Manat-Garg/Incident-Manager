package jira

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
)

func TestOnActionItemUpdated_NoExternalTicket(t *testing.T) {
	plugin := &JiraPlugin{}

	item := &models.ActionItem{
		ID:               uuid.New(),
		IncidentID:       uuid.New(),
		Title:            "Test Item",
		ExternalTicketID: nil,
	}

	err := plugin.OnActionItemUpdated(t.Context(), &models.Incident{}, item)
	if err != nil {
		t.Fatalf("expected nil error when no external ticket, got: %v", err)
	}
}

func TestOnActionItemUpdated_EmptyExternalTicket(t *testing.T) {
	plugin := &JiraPlugin{}

	empty := ""
	item := &models.ActionItem{
		ID:               uuid.New(),
		IncidentID:       uuid.New(),
		Title:            "Test Item",
		ExternalTicketID: &empty,
	}

	err := plugin.OnActionItemUpdated(t.Context(), &models.Incident{}, item)
	if err != nil {
		t.Fatalf("expected nil error when external ticket is empty, got: %v", err)
	}
}

func TestBuildADF_ActionItemUpdateFields(t *testing.T) {
	issueKey := "PROJ-123"
	title := "Updated action item title"
	description := "Updated description"
	assignee := "account-id-123"
	dueDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	fields := map[string]interface{}{
		"summary":     title,
		"description": buildADF(description),
		"assignee": map[string]interface{}{
			"accountId": assignee,
		},
		"duedate": dueDate.Format("2006-01-02"),
	}

	payload := map[string]interface{}{
		"fields": fields,
	}

	f, ok := payload["fields"].(map[string]interface{})
	if !ok {
		t.Fatal("expected fields to be map[string]interface{}")
	}

	if f["summary"] != title {
		t.Errorf("summary = %q, want %q", f["summary"], title)
	}

	descADF, ok := f["description"].(map[string]interface{})
	if !ok {
		t.Fatal("expected description to be map[string]interface{}")
	}
	if descADF["type"] != "doc" {
		t.Errorf("description type = %q, want 'doc'", descADF["type"])
	}

	asg, ok := f["assignee"].(map[string]interface{})
	if !ok {
		t.Fatal("expected assignee to be map[string]interface{}")
	}
	if asg["accountId"] != assignee {
		t.Errorf("assignee.accountId = %q, want %q", asg["accountId"], assignee)
	}

	if f["duedate"] != "2026-07-15" {
		t.Errorf("duedate = %q, want '2026-07-15'", f["duedate"])
	}

	_ = issueKey
}

package jira

import (
	"testing"

	"github.com/sprinklr/im-core/models"
	"gorm.io/datatypes"
)

func TestMapSeverityToPriority(t *testing.T) {
	tests := []struct {
		severity string
		expected string
	}{
		{"SEV0", "Critical"},
		{"SEV1", "Major"},
		{"SEV2", "Medium"},
		{"SEV3", "Minor"},
		{"", "Medium"},
		{"UNKNOWN", "Medium"},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			result := mapSeverityToPriority(tt.severity)
			if result != tt.expected {
				t.Errorf("mapSeverityToPriority(%q) = %q, want %q", tt.severity, result, tt.expected)
			}
		})
	}
}

func TestBuildLabels(t *testing.T) {
	tests := []struct {
		name     string
		incident *models.Incident
		expected []string
	}{
		{
			name:     "empty incident",
			incident: &models.Incident{},
			expected: nil,
		},
		{
			name: "service only",
			incident: &models.Incident{
				Service: "payments",
			},
			expected: []string{"service-payments"},
		},
		{
			name: "team only",
			incident: &models.Incident{
				Team: "platform",
			},
			expected: []string{"team-platform"},
		},
		{
			name: "severity only",
			incident: &models.Incident{
				Severity: "SEV1",
			},
			expected: []string{"severity-sev1"},
		},
		{
			name: "all fields",
			incident: &models.Incident{
				Service:  "payments",
				Team:     "platform",
				Severity: "SEV2",
			},
			expected: []string{"service-payments", "team-platform", "severity-sev2"},
		},
		{
			name: "team with spaces",
			incident: &models.Incident{
				Team: "Platform Ops",
			},
			expected: []string{"team-platform-ops"},
		},
		{
			name: "service with spaces",
			incident: &models.Incident{
				Service: "Messaging Service",
			},
			expected: []string{"service-messaging-service"},
		},
		{
			name: "team with special chars",
			incident: &models.Incident{
				Team: "Platform_Ops (US)",
			},
			expected: []string{"team-platform-ops-us"},
		},
		{
			name: "mixed case normalization",
			incident: &models.Incident{
				Service:  "PaymentGateway",
				Team:     "DATA Engineering",
				Severity: "SEV3",
			},
			expected: []string{"service-paymentgateway", "team-data-engineering", "severity-sev3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildLabels(tt.incident)
			if len(result) != len(tt.expected) {
				t.Errorf("buildLabels() returned %d labels, want %d", len(result), len(tt.expected))
				return
			}
			for i, label := range result {
				if label != tt.expected[i] {
					t.Errorf("buildLabels()[%d] = %q, want %q", i, label, tt.expected[i])
				}
			}
		})
	}
}

func TestExtractExtendedDetails(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		check    func(t *testing.T, d extendedDetails)
	}{
		{
			name:     "nil metadata",
			metadata: nil,
			check: func(t *testing.T, d extendedDetails) {
				if d.Assignee != "" {
					t.Errorf("expected empty assignee, got %q", d.Assignee)
				}
			},
		},
		{
			name:     "empty metadata",
			metadata: map[string]interface{}{},
			check: func(t *testing.T, d extendedDetails) {
				if d.Assignee != "" {
					t.Errorf("expected empty assignee, got %q", d.Assignee)
				}
			},
		},
		{
			name: "no extended_details key",
			metadata: map[string]interface{}{
				"important_urls": []interface{}{"http://example.com"},
			},
			check: func(t *testing.T, d extendedDetails) {
				if d.Assignee != "" {
					t.Errorf("expected empty assignee, got %q", d.Assignee)
				}
			},
		},
		{
			name: "full extended details",
			metadata: map[string]interface{}{
				"extended_details": map[string]interface{}{
					"assignee":              "john@example.com",
					"functional_solutions":  []interface{}{"fix config", "restart service"},
					"causes":                []interface{}{"memory leak", "config drift"},
					"customers":             []interface{}{"cust-1", "cust-2"},
					"impacted_environments": []interface{}{"production", "staging"},
					"regions":               []interface{}{"us-east-1", "eu-west-1"},
					"source_of_requests":    []interface{}{"monitoring", "customer report"},
					"components":            []interface{}{"api-gateway", "auth-service"},
					"additional_notes":      "Critical incident requiring immediate attention",
					"resolution_summary":    "Restarted affected pods",
					"rca_details":           "Memory leak in auth-service v2.3",
					"resolution_steps":      "1. Scale down\n2. Deploy fix\n3. Scale up",
				},
			},
			check: func(t *testing.T, d extendedDetails) {
				assertEqual(t, "assignee", "john@example.com", d.Assignee)
				assertStringSliceEqual(t, "functional_solutions", []string{"fix config", "restart service"}, d.FunctionalSolutions)
				assertStringSliceEqual(t, "causes", []string{"memory leak", "config drift"}, d.Causes)
				assertStringSliceEqual(t, "customers", []string{"cust-1", "cust-2"}, d.Customers)
				assertStringSliceEqual(t, "impacted_environments", []string{"production", "staging"}, d.ImpactedEnvironments)
				assertStringSliceEqual(t, "regions", []string{"us-east-1", "eu-west-1"}, d.Regions)
				assertStringSliceEqual(t, "source_of_requests", []string{"monitoring", "customer report"}, d.SourceOfRequests)
				assertStringSliceEqual(t, "components", []string{"api-gateway", "auth-service"}, d.Components)
				assertEqual(t, "additional_notes", "Critical incident requiring immediate attention", d.AdditionalNotes)
				assertEqual(t, "resolution_summary", "Restarted affected pods", d.ResolutionSummary)
				assertEqual(t, "rca_details", "Memory leak in auth-service v2.3", d.RCADetails)
				assertEqual(t, "resolution_steps", "1. Scale down\n2. Deploy fix\n3. Scale up", d.ResolutionSteps)
			},
		},
		{
			name: "extended_details not a map",
			metadata: map[string]interface{}{
				"extended_details": "not a map",
			},
			check: func(t *testing.T, d extendedDetails) {
				if d.Assignee != "" {
					t.Errorf("expected empty assignee, got %q", d.Assignee)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			details := extractExtendedDetails(tt.metadata)
			tt.check(t, details)
		})
	}
}

func TestExtractStringArray(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		key      string
		expected []string
	}{
		{
			name:     "nil metadata",
			metadata: nil,
			key:      "urls",
			expected: nil,
		},
		{
			name:     "key not present",
			metadata: map[string]interface{}{},
			key:      "urls",
			expected: nil,
		},
		{
			name: "valid array",
			metadata: map[string]interface{}{
				"urls": []interface{}{"http://a.com", "http://b.com"},
			},
			key:      "urls",
			expected: []string{"http://a.com", "http://b.com"},
		},
		{
			name: "array with empty strings",
			metadata: map[string]interface{}{
				"urls": []interface{}{"http://a.com", "", "http://b.com"},
			},
			key:      "urls",
			expected: []string{"http://a.com", "http://b.com"},
		},
		{
			name: "not an array",
			metadata: map[string]interface{}{
				"urls": "not an array",
			},
			key:      "urls",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractStringArray(tt.metadata, tt.key)
			assertStringSliceEqual(t, tt.key, tt.expected, result)
		})
	}
}

func TestExtractAttachments(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		expected []string
	}{
		{
			name:     "nil metadata",
			metadata: nil,
			expected: nil,
		},
		{
			name:     "no attachments",
			metadata: map[string]interface{}{},
			expected: nil,
		},
		{
			name: "valid attachments",
			metadata: map[string]interface{}{
				"attachments": []interface{}{
					map[string]interface{}{"name": "log.txt", "url": "https://example.com/log.txt"},
					map[string]interface{}{"name": "screenshot.png", "url": "https://example.com/screenshot.png"},
				},
			},
			expected: []string{
				"log.txt (https://example.com/log.txt)",
				"screenshot.png (https://example.com/screenshot.png)",
			},
		},
		{
			name: "attachment with url only",
			metadata: map[string]interface{}{
				"attachments": []interface{}{
					map[string]interface{}{"url": "https://example.com/file.txt"},
				},
			},
			expected: []string{"https://example.com/file.txt"},
		},
		{
			name: "not an array",
			metadata: map[string]interface{}{
				"attachments": "not an array",
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractAttachments(tt.metadata)
			if len(result) != len(tt.expected) {
				t.Errorf("extractAttachments() returned %d items, want %d", len(result), len(tt.expected))
				return
			}
			for i, item := range result {
				if item != tt.expected[i] {
					t.Errorf("extractAttachments()[%d] = %q, want %q", i, item, tt.expected[i])
				}
			}
		})
	}
}

func TestBuildStructuredADF_MinimalIncident(t *testing.T) {
	incident := &models.Incident{
		Title:       "Test Incident",
		Description: "Something broke",
		Severity:    "SEV2",
		Service:     "payments",
		Team:        "platform",
		Metadata:    nil,
	}

	adf := buildStructuredADF(incident)

	if adf["type"] != "doc" {
		t.Errorf("expected type 'doc', got %q", adf["type"])
	}
	if adf["version"] != 1 {
		t.Errorf("expected version 1, got %v", adf["version"])
	}

	doc, ok := adf["content"].([]any)
	if !ok {
		t.Fatal("expected content to be []any")
	}

	if len(doc) == 0 {
		t.Fatal("expected non-empty content")
	}

	firstNode := doc[0].(map[string]any)
	if firstNode["type"] != "heading" {
		t.Errorf("expected first node type 'heading', got %q", firstNode["type"])
	}

	attrs, ok := firstNode["attrs"].(map[string]any)
	if !ok {
		t.Fatal("expected heading to have 'attrs' map")
	}
	if attrs["level"] != 1 {
		t.Errorf("expected heading level 1 in attrs, got %v", attrs["level"])
	}
}

func TestBuildStructuredADF_WithExtendedDetails(t *testing.T) {
	incident := &models.Incident{
		Title:       "Test Incident",
		Description: "Something broke",
		Severity:    "SEV1",
		Service:     "payments",
		Team:        "platform",
		Metadata: datatypes.JSONMap{
			"extended_details": map[string]interface{}{
				"customers":  []interface{}{"cust-1", "cust-2"},
				"components": []interface{}{"api-gateway"},
				"regions":    []interface{}{"us-east-1"},
				"assignee":   "john@example.com",
			},
			"important_urls": []interface{}{"https://dashboard.example.com"},
			"attachments": []interface{}{
				map[string]interface{}{"name": "log.txt", "url": "https://example.com/log.txt"},
			},
		},
	}

	adf := buildStructuredADF(incident)

	content := adf["content"].([]any)

	sectionTypes := []string{}
	for _, node := range content {
		n := node.(map[string]any)
		if n["type"] == "heading" {
			attrs, _ := n["attrs"].(map[string]any)
			if attrs != nil && attrs["level"] == 2 {
				headingContent := n["content"].([]any)
				headingText := headingContent[0].(map[string]any)["text"]
				sectionTypes = append(sectionTypes, headingText.(string))
			}
		}
	}

	expectedSections := []string{
		"Affected Customers",
		"Affected Components",
		"Regions",
		"Assignee",
		"Ownership",
		"Severity",
		"Important URLs",
		"Attachments",
	}

	for _, expected := range expectedSections {
		found := false
		for _, actual := range sectionTypes {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected section %q not found in ADF. Found sections: %v", expected, sectionTypes)
		}
	}
}

func TestBuildStructuredADF_SkipsEmptySections(t *testing.T) {
	incident := &models.Incident{
		Title:       "Test Incident",
		Description: "Something broke",
		Severity:    "SEV3",
		Metadata:    datatypes.JSONMap{},
	}

	adf := buildStructuredADF(incident)

	content := adf["content"].([]any)

	sectionTypes := []string{}
	for _, node := range content {
		n := node.(map[string]any)
		if n["type"] == "heading" {
			attrs, _ := n["attrs"].(map[string]any)
			if attrs != nil && attrs["level"] == 2 {
				headingContent := n["content"].([]any)
				headingText := headingContent[0].(map[string]any)["text"]
				sectionTypes = append(sectionTypes, headingText.(string))
			}
		}
	}

	emptySections := []string{
		"Affected Customers",
		"Affected Components",
		"Regions",
		"Environment",
		"Source",
		"Functional Solutions",
		"Causes",
		"Resolution Details",
	}

	for _, emptySection := range emptySections {
		for _, actual := range sectionTypes {
			if actual == emptySection {
				t.Errorf("empty section %q should not be present in ADF", emptySection)
			}
		}
	}
}

func TestBuildStructuredADF_WithResolutionDetails(t *testing.T) {
	incident := &models.Incident{
		Title:       "Resolved Incident",
		Description: "Something broke but is now fixed",
		Severity:    "SEV2",
		Metadata: datatypes.JSONMap{
			"extended_details": map[string]interface{}{
				"resolution_summary": "Restarted pods",
				"rca_details":        "Memory leak",
				"resolution_steps":   "1. Scale down 2. Deploy 3. Scale up",
			},
		},
	}

	adf := buildStructuredADF(incident)

	content := adf["content"].([]any)

	sectionTypes := []string{}
	for _, node := range content {
		n := node.(map[string]any)
		if n["type"] == "heading" {
			headingContent := n["content"].([]any)
			headingText := headingContent[0].(map[string]any)["text"]
			sectionTypes = append(sectionTypes, headingText.(string))
		}
	}

	foundResolution := false
	foundRCA := false
	for _, section := range sectionTypes {
		if section == "Resolution Details" {
			foundResolution = true
		}
		if section == "RCA Details" {
			foundRCA = true
		}
	}

	if !foundResolution {
		t.Error("expected 'Resolution Details' section")
	}
	if !foundRCA {
		t.Error("expected 'RCA Details' section")
	}
}

func TestBuildContext_SeverityMapping(t *testing.T) {
	plugin := &JiraPlugin{
		ProjectKey: "TEST",
		IssueType:  "Story",
	}

	tests := []struct {
		severity         string
		expectedPriority string
	}{
		{"SEV0", "Critical"},
		{"SEV1", "Major"},
		{"SEV2", "Medium"},
		{"SEV3", "Minor"},
		{"", "Medium"},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			incident := &models.Incident{
				Title:       "Test",
				Description: "Test description",
				Severity:    tt.severity,
			}

			ctx := plugin.buildContext(incident)

			priority, ok := ctx["priority"].(string)
			if !ok {
				t.Fatalf("expected priority to be string, got %T", ctx["priority"])
			}
			if priority != tt.expectedPriority {
				t.Errorf("priority = %q, want %q", priority, tt.expectedPriority)
			}
		})
	}
}

func TestBuildContext_UsesStructuredADF(t *testing.T) {
	plugin := &JiraPlugin{
		ProjectKey: "TEST",
		IssueType:  "Story",
	}

	incident := &models.Incident{
		Title:       "Test",
		Description: "Test description",
		Severity:    "SEV1",
		Service:     "payments",
		Team:        "platform",
		Metadata: datatypes.JSONMap{
			"extended_details": map[string]interface{}{
				"customers": []interface{}{"cust-1"},
			},
		},
	}

	ctx := plugin.buildContext(incident)

	adf, ok := ctx["description_adf"].(map[string]any)
	if !ok {
		t.Fatal("expected description_adf to be map[string]any")
	}

	if adf["type"] != "doc" {
		t.Errorf("expected ADF type 'doc', got %q", adf["type"])
	}
	if adf["version"] != 1 {
		t.Errorf("expected ADF version 1, got %v", adf["version"])
	}

	content, ok := adf["content"].([]any)
	if !ok {
		t.Fatal("expected ADF content to be []any")
	}
	if len(content) == 0 {
		t.Fatal("expected non-empty ADF content")
	}
}

func TestADFStructure_Compliance(t *testing.T) {
	incident := &models.Incident{
		Title:       "Test",
		Description: "Test description",
		Severity:    "SEV1",
		Service:     "payments",
		Team:        "Platform Ops",
		Metadata: datatypes.JSONMap{
			"extended_details": map[string]interface{}{
				"customers":  []interface{}{"cust-1"},
				"components": []interface{}{"api-gateway"},
				"causes":     []interface{}{"memory leak"},
				"assignee":   "john@example.com",
			},
		},
	}

	adf := buildStructuredADF(incident)

	validateADFDocument(t, adf)
}

func TestADFStructure_MinimalValidDocument(t *testing.T) {
	incident := &models.Incident{
		Title:       "Minimal",
		Description: "Minimal description",
		Severity:    "SEV3",
	}

	adf := buildStructuredADF(incident)

	if adf["type"] != "doc" {
		t.Errorf("expected type 'doc', got %q", adf["type"])
	}
	if adf["version"] != 1 {
		t.Errorf("expected version 1, got %v", adf["version"])
	}

	content := adf["content"].([]any)
	if len(content) < 2 {
		t.Fatalf("expected at least 2 nodes (heading + paragraph), got %d", len(content))
	}

	heading := content[0].(map[string]any)
	if heading["type"] != "heading" {
		t.Errorf("expected first node type 'heading', got %q", heading["type"])
	}
	attrs := heading["attrs"].(map[string]any)
	if attrs["level"] != 1 {
		t.Errorf("expected heading level 1, got %v", attrs["level"])
	}

	paragraph := content[1].(map[string]any)
	if paragraph["type"] != "paragraph" {
		t.Errorf("expected second node type 'paragraph', got %q", paragraph["type"])
	}
}

func TestADFStructure_HeadingUsesAttrs(t *testing.T) {
	incident := &models.Incident{
		Title:       "Test",
		Description: "Test",
		Severity:    "SEV1",
		Service:     "svc",
		Team:        "team",
	}

	adf := buildStructuredADF(incident)
	content := adf["content"].([]any)

	for _, node := range content {
		n := node.(map[string]any)
		if n["type"] == "heading" {
			_, hasDirectLevel := n["level"]
			if hasDirectLevel {
				t.Error("heading node must NOT have direct 'level' property — must use 'attrs.level'")
			}

			attrs, ok := n["attrs"].(map[string]any)
			if !ok {
				t.Errorf("heading node missing 'attrs' map: %+v", n)
				continue
			}

			level, ok := attrs["level"].(int)
			if !ok {
				t.Errorf("attrs.level must be int, got %T: %+v", attrs["level"], attrs)
				continue
			}

			if level < 1 || level > 6 {
				t.Errorf("heading level must be 1-6, got %d", level)
			}
		}
	}
}

func validateADFDocument(t *testing.T, adf map[string]any) {
	t.Helper()

	if adf["type"] != "doc" {
		t.Errorf("ADF root type must be 'doc', got %q", adf["type"])
	}
	if adf["version"] != 1 {
		t.Errorf("ADF version must be 1, got %v", adf["version"])
	}

	content, ok := adf["content"].([]any)
	if !ok {
		t.Fatal("ADF content must be []any")
	}

	for i, node := range content {
		n := node.(map[string]any)
		nodeType := n["type"].(string)

		switch nodeType {
		case "heading":
			validateHeadingNode(t, i, n)
		case "paragraph":
			validateParagraphNode(t, i, n)
		case "bulletList":
			validateBulletListNode(t, i, n)
		default:
			t.Errorf("unknown ADF node type at index %d: %q", i, nodeType)
		}
	}
}

func validateHeadingNode(t *testing.T, index int, node map[string]any) {
	t.Helper()

	_, hasDirectLevel := node["level"]
	if hasDirectLevel {
		t.Errorf("heading node at index %d must NOT have direct 'level' property", index)
	}

	attrs, ok := node["attrs"].(map[string]any)
	if !ok {
		t.Errorf("heading node at index %d missing 'attrs' map", index)
		return
	}

	level, ok := attrs["level"].(int)
	if !ok {
		t.Errorf("heading node at index %d: attrs.level must be int", index)
		return
	}

	if level < 1 || level > 6 {
		t.Errorf("heading node at index %d: level must be 1-6, got %d", index, level)
	}

	content := node["content"].([]any)
	if len(content) == 0 {
		t.Errorf("heading node at index %d: content must not be empty", index)
	}
}

func validateParagraphNode(t *testing.T, index int, node map[string]any) {
	t.Helper()

	content := node["content"].([]any)
	if len(content) == 0 {
		t.Errorf("paragraph node at index %d: content must not be empty", index)
	}
}

func validateBulletListNode(t *testing.T, index int, node map[string]any) {
	t.Helper()

	content := node["content"].([]any)
	if len(content) == 0 {
		t.Errorf("bulletList node at index %d: content must not be empty", index)
		return
	}

	for j, item := range content {
		listItem := item.(map[string]any)
		if listItem["type"] != "listItem" {
			t.Errorf("bulletList[%d] child at index %d must be 'listItem', got %q", index, j, listItem["type"])
		}
	}
}

// ── Helpers ─────────────────────────────────────────────────────────────────────

func assertEqual(t *testing.T, field, expected, actual string) {
	t.Helper()
	if actual != expected {
		t.Errorf("%s = %q, want %q", field, actual, expected)
	}
}

func assertStringSliceEqual(t *testing.T, field string, expected, actual []string) {
	t.Helper()
	if len(actual) != len(expected) {
		t.Errorf("%s: got %d items, want %d", field, len(actual), len(expected))
		return
	}
	for i, v := range actual {
		if v != expected[i] {
			t.Errorf("%s[%d] = %q, want %q", field, i, v, expected[i])
		}
	}
}

func TestBuildNoteCommentADF_WithDisplayNameAndEmail(t *testing.T) {
	note := &models.Note{
		Text:              "This is a test note",
		Author:            "john@example.com",
		AuthorEmail:       "john@example.com",
		AuthorDisplayName: "John Doe",
	}

	adf := buildNoteCommentADF(note)

	if adf["type"] != "doc" {
		t.Errorf("expected type 'doc', got %q", adf["type"])
	}
	if adf["version"] != 1 {
		t.Errorf("expected version 1, got %v", adf["version"])
	}

	content := adf["content"].([]interface{})

	if len(content) != 2 {
		t.Fatalf("expected 2 paragraphs (author + note), got %d", len(content))
	}

	authorPara := content[0].(map[string]interface{})
	if authorPara["type"] != "paragraph" {
		t.Errorf("expected first node type 'paragraph', got %q", authorPara["type"])
	}

	authorText := authorPara["content"].([]interface{})[0].(map[string]interface{})["text"]
	if authorText != "John Doe (john@example.com)" {
		t.Errorf("expected author text 'John Doe (john@example.com)', got %q", authorText)
	}

	notePara := content[1].(map[string]interface{})
	noteText := notePara["content"].([]interface{})[0].(map[string]interface{})["text"]
	if noteText != "This is a test note" {
		t.Errorf("expected note text 'This is a test note', got %q", noteText)
	}
}

func TestBuildNoteCommentADF_EmailOnly(t *testing.T) {
	note := &models.Note{
		Text:        "Anonymous note",
		Author:      "anon@example.com",
		AuthorEmail: "anon@example.com",
	}

	adf := buildNoteCommentADF(note)
	content := adf["content"].([]interface{})

	if len(content) != 2 {
		t.Fatalf("expected 2 paragraphs, got %d", len(content))
	}

	authorText := content[0].(map[string]interface{})["content"].([]interface{})[0].(map[string]interface{})["text"]
	if authorText != "anon@example.com" {
		t.Errorf("expected author text 'anon@example.com', got %q", authorText)
	}
}

func TestBuildNoteCommentADF_FallbackToAuthor(t *testing.T) {
	note := &models.Note{
		Text:   "Fallback note",
		Author: "legacy-user",
	}

	adf := buildNoteCommentADF(note)
	content := adf["content"].([]interface{})

	if len(content) != 2 {
		t.Fatalf("expected 2 paragraphs, got %d", len(content))
	}

	authorText := content[0].(map[string]interface{})["content"].([]interface{})[0].(map[string]interface{})["text"]
	if authorText != "legacy-user" {
		t.Errorf("expected author text 'legacy-user', got %q", authorText)
	}
}

func TestBuildNoteCommentADF_Multiline(t *testing.T) {
	note := &models.Note{
		Text:              "Line 1\nLine 2\nLine 3",
		AuthorEmail:       "user@test.com",
		AuthorDisplayName: "Test User",
	}

	adf := buildNoteCommentADF(note)
	content := adf["content"].([]interface{})

	if len(content) != 4 {
		t.Fatalf("expected 4 paragraphs (author + 3 lines), got %d", len(content))
	}

	expectedLines := []string{"Test User (user@test.com)", "Line 1", "Line 2", "Line 3"}
	for i, expected := range expectedLines {
		actual := content[i].(map[string]interface{})["content"].([]interface{})[0].(map[string]interface{})["text"]
		if actual != expected {
			t.Errorf("paragraph[%d] text = %q, want %q", i, actual, expected)
		}
	}
}

func TestBuildNoteCommentADF_EmptyNote(t *testing.T) {
	note := &models.Note{
		Text:              "",
		AuthorEmail:       "user@test.com",
		AuthorDisplayName: "Test User",
	}

	adf := buildNoteCommentADF(note)
	content := adf["content"].([]interface{})

	if len(content) != 1 {
		t.Fatalf("expected 1 paragraph (author only), got %d", len(content))
	}
}

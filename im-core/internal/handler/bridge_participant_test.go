package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type testBridgePlugin struct {
	name        string
	failCreate  bool
	failAdd     bool
	createCount int
	addCount    int
	addedEmails []string
}

func (p *testBridgePlugin) Name() string { return p.name }

func (p *testBridgePlugin) CreateBridge(ctx context.Context, incident *models.Incident) (*models.Bridge, error) {
	p.createCount++
	if p.failCreate {
		return nil, &testError{"bridge creation failed"}
	}
	return &models.Bridge{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Provider:   "teams",
		ExternalID: "test-meeting-id",
		URL:        "https://test-meeting-url",
		Metadata:   datatypes.JSONMap{},
	}, nil
}

func (p *testBridgePlugin) AddParticipant(ctx context.Context, bridge *models.Bridge, email, name string) (datatypes.JSONMap, error) {
	p.addCount++
	p.addedEmails = append(p.addedEmails, email)
	if p.failAdd {
		return nil, &testError{"add participant failed"}
	}
	newMetadata := datatypes.JSONMap{}
	for k, v := range bridge.Metadata {
		newMetadata[k] = v
	}
	participants := []string{}
	if existing, found := newMetadata["participants"].([]interface{}); found {
		for _, item := range existing {
			if e, ok := item.(string); ok {
				participants = append(participants, e)
			}
		}
	}
	participants = append(participants, email)
	newMetadata["participants"] = participants
	return newMetadata, nil
}

func (p *testBridgePlugin) GetMeetingParticipants(ctx context.Context, bridge *models.Bridge) ([]plugins.MeetingParticipant, error) {
	return []plugins.MeetingParticipant{}, nil
}

type testError struct {
	msg string
}

func (e *testError) Error() string { return e.msg }

type testDirectoryPlugin struct {
	membersByGroup map[string][]plugins.DirectoryUser
}

func (p *testDirectoryPlugin) SearchUsers(ctx context.Context, query string) ([]plugins.DirectoryUser, error) {
	return nil, nil
}

func (p *testDirectoryPlugin) GetUser(ctx context.Context, userID string) (*plugins.DirectoryUser, error) {
	return nil, nil
}

func (p *testDirectoryPlugin) SearchGroups(ctx context.Context, query string) ([]plugins.DirectoryGroup, error) {
	return nil, nil
}

func (p *testDirectoryPlugin) GetGroupMembers(ctx context.Context, groupID string) ([]plugins.DirectoryUser, error) {
	return p.membersByGroup[groupID], nil
}

func setupBridgeHandlerTest(t *testing.T) (*gorm.DB, *testBridgePlugin, *BridgeParticipantHandler) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}
	if err := db.AutoMigrate(&models.Incident{}, &models.Bridge{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	plugin := &testBridgePlugin{name: "teams"}
	registry := engine.NewPluginRegistry()
	require.NoError(t, registry.RegisterBridgePlugin(plugin))

	svc := service.NewBridgeParticipantService(db, registry)
	handler := NewBridgeParticipantHandler(db, svc, registry)

	return db, plugin, handler
}

func TestBridgeParticipantHandler_CreateBridge_InvalidIncidentID(t *testing.T) {
	_, _, handler := setupBridgeHandlerTest(t)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/invalid-id/bridges", nil)
	c.Params = gin.Params{{Key: "id", Value: "invalid-id"}}

	handler.CreateBridge(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBridgeParticipantHandler_CreateBridge_InvalidJSON(t *testing.T) {
	_, _, handler := setupBridgeHandlerTest(t)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/test-id/bridges", bytes.NewReader([]byte("invalid")))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}

	handler.CreateBridge(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBridgeParticipantHandler_CreateBridge_EmptyName(t *testing.T) {
	_, _, handler := setupBridgeHandlerTest(t)

	body, _ := json.Marshal(map[string]interface{}{
		"name": "   ",
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/test-id/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}

	handler.CreateBridge(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBridgeParticipantHandler_CreateBridge_IncidentNotFound(t *testing.T) {
	_, _, handler := setupBridgeHandlerTest(t)

	body, _ := json.Marshal(map[string]interface{}{
		"name": "Test Bridge",
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+uuid.New().String()+"/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: uuid.New().String()}}

	handler.CreateBridge(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBridgeParticipantHandler_CreateBridge_DirectoryGroup(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}
	if err := db.AutoMigrate(&models.Incident{}, &models.Bridge{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	plugin := &testBridgePlugin{name: "teams"}
	registry := engine.NewPluginRegistry()
	require.NoError(t, registry.RegisterBridgePlugin(plugin))
	require.NoError(t, registry.RegisterDirectoryPlugin(&testDirectoryPlugin{
		membersByGroup: map[string][]plugins.DirectoryUser{
			"entra-group-1": {
				{ID: "u1", DisplayName: "User One", Email: "user1@example.com"},
				{ID: "u2", DisplayName: "User Two", Email: "user2@example.com"},
			},
		},
	}))

	svc := service.NewBridgeParticipantService(db, registry)
	handler := NewBridgeParticipantHandler(db, svc, registry)

	incident := &models.Incident{ID: uuid.New(), Title: "Test Incident"}
	db.Create(incident)

	body, _ := json.Marshal(map[string]interface{}{
		"name":     "Directory Group Bridge",
		"groupIds": []string{"entra-group-1"},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+incident.ID.String()+"/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: incident.ID.String()}}

	handler.CreateBridge(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	if plugin.addCount != 2 {
		t.Fatalf("expected 2 directory member additions, got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_CreateBridge_IndividualsOnly(t *testing.T) {
	db, plugin, handler := setupBridgeHandlerTest(t)

	incident := &models.Incident{ID: uuid.New(), Title: "Test Incident"}
	db.Create(incident)

	body, _ := json.Marshal(map[string]interface{}{
		"name": "Individuals Only Bridge",
		"participants": []map[string]interface{}{
			{"id": "u1", "displayName": "User One", "email": "user1@example.com"},
			{"id": "u2", "displayName": "User Two", "email": "user2@example.com"},
		},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+incident.ID.String()+"/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: incident.ID.String()}}

	handler.CreateBridge(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	if plugin.createCount != 1 {
		t.Fatalf("expected 1 bridge creation, got %d", plugin.createCount)
	}

	if plugin.addCount != 2 {
		t.Fatalf("expected 2 participant additions, got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_CreateBridge_DirectoryGroupAndIndividuals(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}
	if err := db.AutoMigrate(&models.Incident{}, &models.Bridge{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	plugin := &testBridgePlugin{name: "teams"}
	registry := engine.NewPluginRegistry()
	require.NoError(t, registry.RegisterBridgePlugin(plugin))
	require.NoError(t, registry.RegisterDirectoryPlugin(&testDirectoryPlugin{
		membersByGroup: map[string][]plugins.DirectoryUser{
			"entra-group-1": {
				{ID: "u1", DisplayName: "User One", Email: "user1@example.com"},
			},
		},
	}))

	svc := service.NewBridgeParticipantService(db, registry)
	handler := NewBridgeParticipantHandler(db, svc, registry)

	incident := &models.Incident{ID: uuid.New(), Title: "Test Incident"}
	db.Create(incident)

	body, _ := json.Marshal(map[string]interface{}{
		"name":     "Mixed Bridge",
		"groupIds": []string{"entra-group-1"},
		"participants": []map[string]interface{}{
			{"id": "u2", "displayName": "User Two", "email": "user2@example.com"},
		},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+incident.ID.String()+"/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: incident.ID.String()}}

	handler.CreateBridge(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	if plugin.createCount != 1 {
		t.Fatalf("expected 1 bridge creation, got %d", plugin.createCount)
	}

	if plugin.addCount != 2 {
		t.Fatalf("expected 2 participant additions, got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_CreateBridge_DuplicateAcrossSources(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}
	if err := db.AutoMigrate(&models.Incident{}, &models.Bridge{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	plugin := &testBridgePlugin{name: "teams"}
	registry := engine.NewPluginRegistry()
	require.NoError(t, registry.RegisterBridgePlugin(plugin))
	require.NoError(t, registry.RegisterDirectoryPlugin(&testDirectoryPlugin{
		membersByGroup: map[string][]plugins.DirectoryUser{
			"entra-group-1": {
				{ID: "u1", DisplayName: "User One", Email: "user1@example.com"},
			},
		},
	}))

	svc := service.NewBridgeParticipantService(db, registry)
	handler := NewBridgeParticipantHandler(db, svc, registry)

	incident := &models.Incident{ID: uuid.New(), Title: "Test Incident"}
	db.Create(incident)

	body, _ := json.Marshal(map[string]interface{}{
		"name":     "Duplicate Bridge",
		"groupIds": []string{"entra-group-1"},
		"participants": []map[string]interface{}{
			{"id": "u1", "displayName": "User One", "email": "user1@example.com"},
		},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+incident.ID.String()+"/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: incident.ID.String()}}

	handler.CreateBridge(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	if plugin.addCount != 1 {
		t.Fatalf("expected 1 participant addition (deduplicated), got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_CreateBridge_MultipleDirectoryGroups(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}
	if err := db.AutoMigrate(&models.Incident{}, &models.Bridge{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	plugin := &testBridgePlugin{name: "teams"}
	registry := engine.NewPluginRegistry()
	require.NoError(t, registry.RegisterBridgePlugin(plugin))
	require.NoError(t, registry.RegisterDirectoryPlugin(&testDirectoryPlugin{
		membersByGroup: map[string][]plugins.DirectoryUser{
			"entra-group-1": {
				{ID: "u1", DisplayName: "User One", Email: "user1@example.com"},
			},
			"entra-group-2": {
				{ID: "u2", DisplayName: "User Two", Email: "user2@example.com"},
			},
		},
	}))

	svc := service.NewBridgeParticipantService(db, registry)
	handler := NewBridgeParticipantHandler(db, svc, registry)

	incident := &models.Incident{ID: uuid.New(), Title: "Test Incident"}
	db.Create(incident)

	body, _ := json.Marshal(map[string]interface{}{
		"name":     "Multi-Group Bridge",
		"groupIds": []string{"entra-group-1", "entra-group-2"},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+incident.ID.String()+"/bridges", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: incident.ID.String()}}

	handler.CreateBridge(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	if plugin.addCount != 2 {
		t.Fatalf("expected 2 participant additions, got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_ListBridges(t *testing.T) {
	db, _, handler := setupBridgeHandlerTest(t)

	incident := &models.Incident{ID: uuid.New(), Title: "Test Incident"}
	db.Create(incident)

	db.Create(&models.Bridge{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Provider:   "teams",
		ExternalID: "meeting-1",
		URL:        "https://meeting-1",
		Metadata:   datatypes.JSONMap{"meeting_subject": "Bridge One"},
	})
	db.Create(&models.Bridge{
		ID:         uuid.New(),
		IncidentID: incident.ID,
		Provider:   "teams",
		ExternalID: "meeting-2",
		URL:        "https://meeting-2",
		Metadata:   datatypes.JSONMap{"meeting_subject": "Bridge Two"},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/incidents/"+incident.ID.String()+"/bridges", nil)
	c.Params = gin.Params{{Key: "id", Value: incident.ID.String()}}

	handler.ListBridges(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	bridges, ok := resp["bridges"].([]interface{})
	if !ok {
		t.Fatalf("expected bridges array")
	}

	if len(bridges) != 2 {
		t.Fatalf("expected 2 bridges, got %d", len(bridges))
	}
}

func TestBridgeParticipantHandler_AddParticipants_RejectsBridgeOutsideIncident(t *testing.T) {
	db, plugin, handler := setupBridgeHandlerTest(t)

	requestIncident := &models.Incident{ID: uuid.New(), Title: "Requested Incident"}
	otherIncident := &models.Incident{ID: uuid.New(), Title: "Other Incident"}
	db.Create(requestIncident)
	db.Create(otherIncident)

	bridge := &models.Bridge{
		ID:         uuid.New(),
		IncidentID: otherIncident.ID,
		Provider:   "teams",
		ExternalID: "meeting-1",
		URL:        "https://meeting-1",
		Metadata:   datatypes.JSONMap{},
	}
	db.Create(bridge)

	body, _ := json.Marshal(map[string]interface{}{
		"participants": []map[string]interface{}{
			{"id": "u1", "displayName": "User One", "email": "user1@example.com"},
		},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+requestIncident.ID.String()+"/bridges/"+bridge.ID.String()+"/participants", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{
		{Key: "id", Value: requestIncident.ID.String()},
		{Key: "bridgeId", Value: bridge.ID.String()},
	}

	handler.AddParticipants(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	if plugin.addCount != 0 {
		t.Fatalf("expected no participant additions, got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_AddGroups_RejectsBridgeOutsideIncident(t *testing.T) {
	db, plugin, handler := setupBridgeHandlerTest(t)

	requestIncident := &models.Incident{ID: uuid.New(), Title: "Requested Incident"}
	otherIncident := &models.Incident{ID: uuid.New(), Title: "Other Incident"}
	db.Create(requestIncident)
	db.Create(otherIncident)

	bridge := &models.Bridge{
		ID:         uuid.New(),
		IncidentID: otherIncident.ID,
		Provider:   "teams",
		ExternalID: "meeting-1",
		URL:        "https://meeting-1",
		Metadata:   datatypes.JSONMap{},
	}
	db.Create(bridge)

	body, _ := json.Marshal(map[string]interface{}{
		"groupIds": []string{"entra-group-1"},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/incidents/"+requestIncident.ID.String()+"/bridges/"+bridge.ID.String()+"/groups", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{
		{Key: "id", Value: requestIncident.ID.String()},
		{Key: "bridgeId", Value: bridge.ID.String()},
	}

	handler.AddGroups(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	if plugin.addCount != 0 {
		t.Fatalf("expected no group member additions, got %d", plugin.addCount)
	}
}

func TestBridgeParticipantHandler_GetBridgeParticipants_RejectsBridgeOutsideIncident(t *testing.T) {
	db, _, handler := setupBridgeHandlerTest(t)

	requestIncident := &models.Incident{ID: uuid.New(), Title: "Requested Incident"}
	otherIncident := &models.Incident{ID: uuid.New(), Title: "Other Incident"}
	db.Create(requestIncident)
	db.Create(otherIncident)

	bridge := &models.Bridge{
		ID:         uuid.New(),
		IncidentID: otherIncident.ID,
		Provider:   "teams",
		ExternalID: "meeting-1",
		URL:        "https://meeting-1",
		Metadata:   datatypes.JSONMap{},
	}
	db.Create(bridge)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/incidents/"+requestIncident.ID.String()+"/bridges/"+bridge.ID.String()+"/participants", nil)
	c.Params = gin.Params{
		{Key: "id", Value: requestIncident.ID.String()},
		{Key: "bridgeId", Value: bridge.ID.String()},
	}

	handler.GetBridgeParticipants(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

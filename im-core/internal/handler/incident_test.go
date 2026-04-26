package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestIncidentHandlerCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if err := db.AutoMigrate(&models.Incident{}); err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	router := gin.New()

	handler := &IncidentHandler{
		db: db,
		wf: &config.WorkflowConfig{Name: "default-workflow", InitialState: "open"},
	}

	router.POST("/incidents", handler.Create)

	reqBody := createIncidentRequest{
		Title:       "Test Incident",
		Description: "This is a test incident",
		Severity:    "high",
		Service:     "payment-service",
		Assignment: struct {
			TeamID            string `json:"team_id" binding:"required"`
			IncidentCommander string `json:"incident_commander"`
		}{
			TeamID: "backend-team",
		},
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/incidents", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var respIncident models.Incident
	json.Unmarshal(w.Body.Bytes(), &respIncident)

	assert.Equal(t, "Test Incident", respIncident.Title)
	assert.Equal(t, "high", respIncident.Severity)
	assert.Equal(t, "payment-service", respIncident.Service)
	assert.Equal(t, "backend-team", respIncident.Team)
}

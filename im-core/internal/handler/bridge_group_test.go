package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/internal/authz"
	"github.com/sprinklr/im-core/internal/middleware"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}
	if err := db.AutoMigrate(
		&models.BridgeGroup{},
		&models.BridgeGroupMember{},
	); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}
	return db
}

func newTestBridgeGroupService(db *gorm.DB) *service.BridgeGroupService {
	return service.NewBridgeGroupService(db)
}

func setupTestRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	authz.SetGroupPermissions(map[string][]string{
		"admin_group":   {"bridge.groups.manage", "incident.read"},
		"regular_group": {"incident.read"},
	})

	router := gin.New()
	router.Use(middleware.CORS())

	api := router.Group("/api")
	api.Use(func(c *gin.Context) {
		c.Set("user_oid", "test-user-oid")
		c.Set("user_email", "test@example.com")
		c.Set("user_groups", []string{"admin_group"})
		c.Next()
	})

	svc := newTestBridgeGroupService(db)
	handler := NewBridgeGroupHandler(db, svc)

	api.GET("/groups", middleware.RequirePermission("bridge.groups.manage"), handler.List)
	api.POST("/groups", middleware.RequirePermission("bridge.groups.manage"), handler.Create)
	api.GET("/groups/:id", middleware.RequirePermission("bridge.groups.manage"), handler.GetByID)
	api.PUT("/groups/:id", middleware.RequirePermission("bridge.groups.manage"), handler.Update)
	api.DELETE("/groups/:id", middleware.RequirePermission("bridge.groups.manage"), handler.Delete)
	api.POST("/groups/:id/members", middleware.RequirePermission("bridge.groups.manage"), handler.AddMembers)
	api.DELETE("/groups/:id/members/:memberId", middleware.RequirePermission("bridge.groups.manage"), handler.RemoveMember)

	return router
}

func performRequest(t *testing.T, router *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var w *httptest.ResponseRecorder
	var req *http.Request

	if body != nil {
		jsonBody, _ := json.Marshal(body)
		req = httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}

	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestBridgeGroup_CRUD(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(t, db)

	var groupID string

	t.Run("create group", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
			"name": "Test Group",
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		groupID = resp["id"].(string)
	})

	t.Run("list groups", func(t *testing.T) {
		w := performRequest(t, router, "GET", "/api/groups", nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("get group by id", func(t *testing.T) {
		w := performRequest(t, router, "GET", "/api/groups/"+groupID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("update group", func(t *testing.T) {
		w := performRequest(t, router, "PUT", "/api/groups/"+groupID, map[string]interface{}{
			"name": "Updated Group",
		})
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("delete group", func(t *testing.T) {
		w := performRequest(t, router, "DELETE", "/api/groups/"+groupID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})
}

func TestBridgeGroup_DuplicateName(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(t, db)

	w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
		"name": "Duplicate Test",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	w = performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
		"name": "duplicate test",
	})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate name, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBridgeGroup_Validation(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(t, db)

	t.Run("empty name", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
			"name": "",
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for empty name, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("whitespace-only name", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
			"name": "   ",
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for whitespace name, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("name too long", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
			"name": string(make([]byte, 101)),
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for long name, got %d: %s", w.Code, w.Body.String())
		}
	})
}

func TestBridgeGroup_Members(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(t, db)

	var groupID string

	t.Run("create group", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
			"name": "Member Test Group",
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		groupID = resp["id"].(string)
	})

	t.Run("add members", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups/"+groupID+"/members", map[string]interface{}{
			"members": []map[string]interface{}{
				{"userId": "user-1", "displayName": "User One", "email": "user1@example.com"},
				{"userId": "user-2", "displayName": "User Two", "email": "user2@example.com"},
			},
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("add duplicate member (safe ignore)", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups/"+groupID+"/members", map[string]interface{}{
			"members": []map[string]interface{}{
				{"userId": "user-1", "displayName": "User One", "email": "user1@example.com"},
			},
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201 for safe duplicate ignore, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("get group with members", func(t *testing.T) {
		w := performRequest(t, router, "GET", "/api/groups/"+groupID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		members := resp["members"].([]interface{})
		if len(members) != 2 {
			t.Fatalf("expected 2 members, got %d", len(members))
		}
	})

	t.Run("remove member", func(t *testing.T) {
		var resp map[string]interface{}
		w := performRequest(t, router, "GET", "/api/groups/"+groupID, nil)
		json.Unmarshal(w.Body.Bytes(), &resp)
		members := resp["members"].([]interface{})
		memberID := members[0].(map[string]interface{})["id"].(string)

		w = performRequest(t, router, "DELETE", "/api/groups/"+groupID+"/members/"+memberID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})
}

func TestBridgeGroup_CascadeDelete(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(t, db)

	var groupID string

	t.Run("create group with members", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups", map[string]interface{}{
			"name": "Cascade Test Group",
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		groupID = resp["id"].(string)
	})

	t.Run("add members", func(t *testing.T) {
		w := performRequest(t, router, "POST", "/api/groups/"+groupID+"/members", map[string]interface{}{
			"members": []map[string]interface{}{
				{"userId": "user-a", "displayName": "User A", "email": "usera@example.com"},
				{"userId": "user-b", "displayName": "User B", "email": "userb@example.com"},
			},
		})
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("delete group cascades to members", func(t *testing.T) {
		w := performRequest(t, router, "DELETE", "/api/groups/"+groupID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}

		var memberCount int64
		db.Table("bridge_group_members").Where("group_id = ?", groupID).Count(&memberCount)
		if memberCount != 0 {
			t.Fatalf("expected 0 members after cascade delete, got %d", memberCount)
		}
	})
}

func TestBridgeGroup_Authorization(t *testing.T) {
	db := setupTestDB(t)
	gin.SetMode(gin.TestMode)

	authz.SetGroupPermissions(map[string][]string{
		"admin_group":   {"bridge.groups.manage"},
		"regular_group": {"incident.read"},
	})

	svc := newTestBridgeGroupService(db)
	handler := NewBridgeGroupHandler(db, svc)

	t.Run("authorized user can access", func(t *testing.T) {
		router := gin.New()
		api := router.Group("/api")
		api.Use(func(c *gin.Context) {
			c.Set("user_oid", "admin-oid")
			c.Set("user_email", "admin@example.com")
			c.Set("user_groups", []string{"admin_group"})
			c.Next()
		})
		api.GET("/groups", middleware.RequirePermission("bridge.groups.manage"), handler.List)

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/groups", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 for authorized user, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("unauthorized user is denied", func(t *testing.T) {
		router := gin.New()
		api := router.Group("/api")
		api.Use(func(c *gin.Context) {
			c.Set("user_oid", "regular-oid")
			c.Set("user_email", "regular@example.com")
			c.Set("user_groups", []string{"regular_group"})
			c.Next()
		})
		api.GET("/groups", middleware.RequirePermission("bridge.groups.manage"), handler.List)

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/groups", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for unauthorized user, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("missing auth context is denied", func(t *testing.T) {
		router := gin.New()
		api := router.Group("/api")
		api.GET("/groups", middleware.RequirePermission("bridge.groups.manage"), handler.List)

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/groups", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for missing auth context, got %d: %s", w.Code, w.Body.String())
		}
	})
}

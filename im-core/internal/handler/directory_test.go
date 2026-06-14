package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/plugins"
)

type fakeDirectoryPlugin struct{}

func (p *fakeDirectoryPlugin) SearchUsers(ctx context.Context, query string) ([]plugins.DirectoryUser, error) {
	return []plugins.DirectoryUser{
		{ID: "u1", DisplayName: "User One", Email: "user1@example.com", UPN: "user1@example.com"},
	}, nil
}

func (p *fakeDirectoryPlugin) GetUser(ctx context.Context, userID string) (*plugins.DirectoryUser, error) {
	return &plugins.DirectoryUser{ID: userID, DisplayName: "User One", Email: "user1@example.com"}, nil
}

func (p *fakeDirectoryPlugin) SearchGroups(ctx context.Context, query string) ([]plugins.DirectoryGroup, error) {
	return []plugins.DirectoryGroup{
		{ID: "g1", DisplayName: "Group One", Mail: "group1@example.com", MemberCount: 2},
	}, nil
}

func (p *fakeDirectoryPlugin) GetGroupMembers(ctx context.Context, groupID string) ([]plugins.DirectoryUser, error) {
	return []plugins.DirectoryUser{
		{ID: "u1", DisplayName: "User One", Email: "user1@example.com"},
		{ID: "u2", DisplayName: "User Two", Email: "user2@example.com"},
	}, nil
}

func TestDirectoryHandler_SearchUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewDirectoryHandler(&fakeDirectoryPlugin{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/directory/users/search?q=user", nil)

	h.SearchUsers(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDirectoryHandler_SearchUsers_NilPlugin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewDirectoryHandler(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/directory/users/search?q=user", nil)

	h.SearchUsers(c)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDirectoryHandler_SearchGroups(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewDirectoryHandler(&fakeDirectoryPlugin{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/directory/groups/search?q=group", nil)

	h.SearchGroups(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDirectoryHandler_GetGroupMembers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewDirectoryHandler(&fakeDirectoryPlugin{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/directory/groups/g1/members", nil)
	c.Params = gin.Params{{Key: "id", Value: "g1"}}

	h.GetGroupMembers(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

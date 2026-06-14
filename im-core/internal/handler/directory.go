package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/plugins"
)

type DirectoryHandler struct {
	plugin plugins.DirectoryPlugin
}

func NewDirectoryHandler(plugin plugins.DirectoryPlugin) *DirectoryHandler {
	return &DirectoryHandler{plugin: plugin}
}

type directoryUserResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
}

type directoryGroupResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Mail        string `json:"mail"`
	MemberCount int    `json:"memberCount"`
}

func (h *DirectoryHandler) SearchUsers(c *gin.Context) {
	if h.plugin == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "directory plugin not configured"})
		return
	}

	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' is required"})
		return
	}

	slog.DebugContext(c.Request.Context(), "directory handler: search users",
		"query", query,
	)
	slog.InfoContext(c.Request.Context(), "directory handler: search users",
		"query_length", len(query),
	)

	users, err := h.plugin.SearchUsers(c.Request.Context(), query)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "directory handler: search users failed",
			"query_length", len(query),
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user search failed"})
		return
	}

	result := make([]directoryUserResponse, 0, len(users))
	for _, u := range users {
		result = append(result, directoryUserResponse{
			ID:          u.ID,
			DisplayName: u.DisplayName,
			Email:       u.Email,
		})
	}

	c.JSON(http.StatusOK, gin.H{"users": result})
}

func (h *DirectoryHandler) SearchGroups(c *gin.Context) {
	if h.plugin == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "directory plugin not configured"})
		return
	}

	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' is required"})
		return
	}

	slog.DebugContext(c.Request.Context(), "directory handler: search groups",
		"query", query,
	)
	slog.InfoContext(c.Request.Context(), "directory handler: search groups",
		"query_length", len(query),
	)

	groups, err := h.plugin.SearchGroups(c.Request.Context(), query)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "directory handler: search groups failed",
			"query_length", len(query),
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "group search failed"})
		return
	}

	result := make([]directoryGroupResponse, 0, len(groups))
	for _, g := range groups {
		result = append(result, directoryGroupResponse{
			ID:          g.ID,
			DisplayName: g.DisplayName,
			Mail:        g.Mail,
			MemberCount: g.MemberCount,
		})
	}

	c.JSON(http.StatusOK, gin.H{"groups": result})
}

func (h *DirectoryHandler) GetGroupMembers(c *gin.Context) {
	if h.plugin == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "directory plugin not configured"})
		return
	}

	groupID := c.Param("id")
	if groupID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group ID is required"})
		return
	}

	slog.InfoContext(c.Request.Context(), "directory handler: get group members",
		"group_id", groupID,
	)

	members, err := h.plugin.GetGroupMembers(c.Request.Context(), groupID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "directory handler: get group members failed",
			"group_id", groupID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get group members"})
		return
	}

	result := make([]directoryUserResponse, 0, len(members))
	for _, m := range members {
		result = append(result, directoryUserResponse{
			ID:          m.ID,
			DisplayName: m.DisplayName,
			Email:       m.Email,
		})
	}

	c.JSON(http.StatusOK, gin.H{"members": result})
}

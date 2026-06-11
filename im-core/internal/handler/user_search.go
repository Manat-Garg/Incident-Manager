package handler

import (
	"log/slog"
	"net/http"

	"github.com/sprinklr/im-core/internal/service"

	"github.com/gin-gonic/gin"
)

type UserSearchHandler struct {
	userSearchService *service.UserSearchService
}

func NewUserSearchHandler(userSearchService *service.UserSearchService) *UserSearchHandler {
	return &UserSearchHandler{
		userSearchService: userSearchService,
	}
}

func (h *UserSearchHandler) searchUsers(c *gin.Context) {
	query := c.Query("q")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' is required"})
		return
	}

	slog.DebugContext(c.Request.Context(), "user search endpoint: request received",
		"query", query,
	)

	results, err := h.userSearchService.SearchUsers(c.Request.Context(), query)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "user search endpoint: search failed",
			"query", query,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user search failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": results})
}

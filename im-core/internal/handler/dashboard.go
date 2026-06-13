package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/internal/service"
	"gorm.io/gorm"
)

// DashboardHandler serves the dashboard aggregation endpoint.
type DashboardHandler struct {
	svc *service.DashboardService
}

// NewDashboardHandler creates a new dashboard handler.
func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	wf := config.GetWorkflow()
	return &DashboardHandler{
		svc: service.NewDashboardService(db, wf),
	}
}

// GetDashboard returns the complete dashboard payload.
// GET /api/dashboard
func (h *DashboardHandler) GetDashboard(c *gin.Context) {
	window := service.DefaultAggregationWindow()

	// Optional query params to override the window
	if days := c.Query("days"); days != "" {
		if d, err := strconv.Atoi(days); err == nil && d > 0 {
			now := time.Now().UTC()
			window = service.DashboardAggregationWindow{
				Since: now.AddDate(0, 0, -d),
				Until: now,
			}
		}
	}

	data, err := h.svc.GetDashboard(window)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to aggregate dashboard data"})
		return
	}

	c.JSON(http.StatusOK, data)
}

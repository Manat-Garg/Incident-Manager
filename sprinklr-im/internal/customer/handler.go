package customer

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	core "github.com/sprinklr/im-core/api"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

// RegisterRoutes registers customer routes onto the authenticated /api group.
func (h *Handler) RegisterRoutes(api *gin.RouterGroup) {
	api.GET("/customers",
		core.RequirePermission("incident.list"),
		h.listCustomers,
	)
	api.GET("/customers/:partnerId/incidents",
		core.RequirePermission("incident.read"),
		h.listCustomerIncidents,
	)
}

func (h *Handler) listCustomers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	result, err := h.store.List(ListParams{
		Env:      c.Query("env"),
		Search:   c.Query("q"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) listCustomerIncidents(c *gin.Context) {
	partnerID := c.Param("partnerId")
	severity := c.Query("severity")
	state := c.Query("state")

	incidents, err := h.store.IncidentsByCustomerID(partnerID, severity, state)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"incidents": incidents})
}

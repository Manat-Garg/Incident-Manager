package handler

import (
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, registry *engine.PluginRegistry, authMiddleware gin.HandlerFunc) *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORS())
	router.GET("/healthz", HealthCheck)

	api := router.Group("/api")
	api.Use(authMiddleware)

	api.GET("/workflow", getWorkflow)

	incidentHandler := NewIncidentHandler(db, registry)

	api.GET("/me", Me)

	api.GET("/workflow/states", getStates)
	api.GET("/workflow/transitions", getTransitions)
	api.GET("/workflow/timing-keys", getTimingKeys)

	api.POST("/incident",
		middleware.RequirePermission("incident.create"),
		incidentHandler.Create,
	)

	api.GET("/incidents",
		middleware.RequirePermission("incident.list"),
		incidentHandler.List,
	)

	api.GET("/incidents/:id",
		middleware.RequirePermission("incident.read"),
		incidentHandler.GetByID,
	)

	api.PATCH("/incidents/:id",
		middleware.RequirePermission("incident.update"),
		incidentHandler.Update,
	)

	api.GET("/incidents/:id/bridge",
		middleware.RequirePermission("bridge.manage"),
		incidentHandler.GetBridge,
	)

	api.POST("/incidents/:id/bridge/participants",
		middleware.RequirePermission("bridge.manage"),
		incidentHandler.AddBridgeParticipant,
	)

	api.POST("/incidents/:id/transition",
		middleware.RequirePermission("incident.transition"),
		incidentHandler.Transition,
	)

	api.GET("/incidents/:id/timeline",
		middleware.RequirePermission("incident.read"),
		incidentHandler.GetTimeline,
	)

	api.GET("/attachments/:id/download",
		middleware.RequirePermission("incident.read"),
		incidentHandler.DownloadAttachment,
	)

	return router
}

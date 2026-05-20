package handler

import (
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, registry *engine.PluginRegistry) *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORS())
	router.GET("/healthz", HealthCheck)

	api := router.Group("/api")

	api.Use(middleware.AuthMiddleware())
	api.GET("/workflow", getWorkflow)

	incidentHandler := NewIncidentHandler(db, registry)

	api.POST("/incident", incidentHandler.Create)
	api.GET("/incidents", incidentHandler.List)
	api.GET("/incidents/:id", incidentHandler.GetByID)

	// PHASE 2: Bridge endpoints
	api.GET("/incidents/:id/bridge", incidentHandler.GetBridge)
	api.POST("/incidents/:id/bridge/participants", incidentHandler.AddBridgeParticipant)

	return router
}

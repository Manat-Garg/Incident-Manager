package handler

import (
	"github.com/sprinklr/im-core/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORS())
	router.GET("/healthz", HealthCheck)

	api := router.Group("/api")

	// TODO : Add required middlewares

	api.GET("/workflow", getWorkflow)

	incidentHandler := NewIncidentHandler(db)

	api.POST("/incident", incidentHandler.Create)
	api.GET("/incidents", incidentHandler.List)
	api.GET("/incidents/:id", incidentHandler.GetByID)

	return router
}

package handler

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/middleware"
	"github.com/sprinklr/im-core/internal/service"
	"github.com/sprinklr/im-core/storage"
	"gorm.io/gorm"
)

// RouteRegistrar can inject additional routes onto the authenticated /api group.
// Pass nil if no extra routes are needed.
type RouteRegistrar func(api *gin.RouterGroup)

func SetupRouter(
	db *gorm.DB,
	registry *engine.PluginRegistry,
	authMiddleware gin.HandlerFunc,
	storageProvider storage.StorageProvider,
	summaryTrigger func(uuid.UUID),
	extraRoutes RouteRegistrar,
) (*gin.Engine, *IncidentNoteHandler, *IncidentTimelineHandler, *IncidentHandler) {
	router := gin.Default()
	router.Use(middleware.CORS())
	router.GET("/healthz", HealthCheck)

	api := router.Group("/api")
	api.Use(authMiddleware)

	api.GET("/workflow", getWorkflow)

	incidentHandler := NewIncidentHandler(db, registry)
	timelineHandler := NewIncidentTimelineHandler(db)
	timingHandler := NewIncidentTimingHandler(db)
	noteHandler := NewIncidentNoteHandler(db, registry)
	actionItemHandler := NewIncidentActionItemHandler(db, registry)
	rcaHandler := NewRCAHandler(db, registry)

	attachmentService := service.NewAttachmentService(db, storageProvider)
	attachmentHandler := NewAttachmentHandler(attachmentService)
	dashboardHandler := NewDashboardHandler(db)

	usersPlugin, err := registry.GetUsersPlugin()
	if err == nil {
		userSearchService := service.NewUserSearchService(usersPlugin)
		userSearchHandler := NewUserSearchHandler(userSearchService)
		api.GET("/users/search",
			middleware.RequirePermission("incident.read"),
			userSearchHandler.searchUsers,
		)
	} else {
		slog.Warn("UsersPlugin not configured — /users/search endpoint unavailable",
			"error", err,
		)
	}

	stakeholderService := service.NewStakeholderService(db)
	stakeholderHandler := NewStakeholderHandler(db, stakeholderService)

	api.POST("/incidents/:id/stakeholders",
		middleware.RequirePermission("incident.update"),
		stakeholderHandler.AddStakeholders,
	)

	api.DELETE("/incidents/:id/stakeholders/:userId",
		middleware.RequirePermission("incident.update"),
		stakeholderHandler.RemoveStakeholder,
	)

	api.GET("/incidents/:id/stakeholders",
		middleware.RequirePermission("incident.read"),
		stakeholderHandler.GetStakeholders,
	)

	slog.Info("Stakeholder routes registered")

	// Hierarchical RCA approval chain (levels + level-scoped owners + per-level approval).
	approvalLevelHandler := NewApprovalLevelHandler(db, registry)
	api.GET("/incidents/:id/approval-chain",
		middleware.RequirePermission("incident.read"),
		approvalLevelHandler.GetChain,
	)
	api.POST("/incidents/:id/approval-levels",
		middleware.RequirePermission("incident.update"),
		approvalLevelHandler.AddLevel,
	)
	api.DELETE("/incidents/:id/approval-levels/:level",
		middleware.RequirePermission("incident.update"),
		approvalLevelHandler.RemoveLevel,
	)
	api.POST("/incidents/:id/approval-levels/:level/owners",
		middleware.RequirePermission("incident.update"),
		approvalLevelHandler.AddOwners,
	)
	api.DELETE("/incidents/:id/approval-owners/:userId",
		middleware.RequirePermission("incident.update"),
		approvalLevelHandler.RemoveOwner,
	)
	api.POST("/incidents/:id/approval-levels/:level/approve",
		middleware.RequirePermission("incident.update"),
		approvalLevelHandler.ApproveLevel,
	)
	slog.Info("Approval-chain routes registered")

	// Directory plugin routes (Entra ID user/group discovery)
	directoryPlugin, directoryErr := registry.GetDirectoryPlugin()
	if directoryErr == nil && directoryPlugin != nil {
		directoryHandler := NewDirectoryHandler(directoryPlugin)

		api.GET("/directory/users/search",
			middleware.RequirePermission("incident.read"),
			directoryHandler.SearchUsers,
		)

		api.GET("/directory/groups/search",
			middleware.RequirePermission("bridge.manage"),
			directoryHandler.SearchGroups,
		)

		api.GET("/directory/groups/:id/members",
			middleware.RequirePermission("bridge.manage"),
			directoryHandler.GetGroupMembers,
		)

		slog.Info("Directory routes registered")
	} else {
		slog.Warn("DirectoryPlugin not configured — /directory endpoints unavailable",
			"error", directoryErr,
		)
	}

	api.GET("/me", Me)

	api.GET("/workflow/states", getStates)
	api.GET("/workflow/transitions", getTransitions)
	api.GET("/workflow/timing-keys", getTimingKeys)

	// Form-options endpoints are intentionally unauthenticated.
	// These serve static configuration data used by the incident creation
	// form and do not expose sensitive information. The values are derived
	// from server-side config files, not from user-specific or tenant data.
	// Authorization is enforced at the incident CRUD level, not at the
	// form-metadata level.
	api.GET("/form-options", getFormOptions)
	api.GET("/form-options/:category", getFormOptionCategory)

	api.GET("/dashboard",
		middleware.RequirePermission("incident.list"),
		dashboardHandler.GetDashboard,
	)

	// Protected services endpoint (RBAC)
	api.GET("/services", middleware.RequirePermission("incident.create"), func(c *gin.Context) {
		getServices(c, registry)
	})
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

	bridgeParticipantService := service.NewBridgeParticipantService(db, registry)
	bridgeParticipantHandler := NewBridgeParticipantHandler(db, bridgeParticipantService, registry)

	api.GET("/incidents/:id/bridges",
		middleware.RequirePermission("bridge.manage"),
		bridgeParticipantHandler.ListBridges,
	)

	api.POST("/incidents/:id/bridges",
		middleware.RequirePermission("bridge.manage"),
		bridgeParticipantHandler.CreateBridge,
	)

	api.POST("/incidents/:id/bridges/:bridgeId/participants",
		middleware.RequirePermission("bridge.manage"),
		bridgeParticipantHandler.AddParticipants,
	)

	api.POST("/incidents/:id/bridges/:bridgeId/groups",
		middleware.RequirePermission("bridge.manage"),
		bridgeParticipantHandler.AddGroups,
	)

	api.GET("/incidents/:id/bridges/:bridgeId/participants",
		middleware.RequirePermission("bridge.manage"),
		bridgeParticipantHandler.GetBridgeParticipants,
	)

	slog.Info("Bridge participant routes registered")

	api.POST("/incidents/:id/transition",
		middleware.RequirePermission("incident.transition"),
		incidentHandler.Transition,
	)

	api.GET("/incidents/:id/timeline",
		middleware.RequirePermission("incident.read"),
		timelineHandler.ListEntries,
	)

	api.POST("/incidents/:id/timeline",
		middleware.RequirePermission("incident.update"),
		timelineHandler.CreateEntry,
	)

	api.PUT("/incidents/:id/timeline/:timelineId",
		middleware.RequirePermission("incident.update"),
		timelineHandler.UpdateEntry,
	)

	api.DELETE("/incidents/:id/timeline/:timelineId",
		middleware.RequirePermission("incident.update"),
		timelineHandler.DeleteEntry,
	)

	api.GET("/incidents/:id/summary",
		middleware.RequirePermission("incident.read"),
		func(c *gin.Context) {
			getIncidentSummary(c, db)
		},
	)

	api.GET("/incidents/:id/state-timings",
		middleware.RequirePermission("incident.read"),
		timingHandler.GetStateTimings,
	)

	api.POST("/incidents/:id/state-timings",
		middleware.RequirePermission("incident.update"),
		timingHandler.UpsertStateTiming,
	)

	api.GET("/incidents/:id/notes",
		middleware.RequirePermission("incident.read"),
		noteHandler.ListNotes,
	)

	api.POST("/incidents/:id/notes",
		middleware.RequirePermission("incident.update"),
		noteHandler.CreateNote,
	)

	api.POST("/incidents/:id/attachments",
		middleware.RequirePermission("incident.update"),
		attachmentHandler.UploadAttachment,
	)

	api.GET("/incidents/:id/attachments",
		middleware.RequirePermission("incident.read"),
		attachmentHandler.ListAttachments,
	)

	api.GET("/attachments/:id/download",
		middleware.RequirePermission("incident.read"),
		attachmentHandler.DownloadAttachment,
	)

	api.DELETE("/attachments/:id",
		middleware.RequirePermission("incident.update"),
		attachmentHandler.DeleteAttachment,
	)

	api.GET("/incidents/:id/action-items",
		middleware.RequirePermission("incident.read"),
		actionItemHandler.ListActionItems,
	)

	api.POST("/incidents/:id/action-items",
		middleware.RequirePermission("incident.update"),
		actionItemHandler.CreateActionItem,
	)

	api.PUT("/incidents/:id/action-items/:actionItemId",
		middleware.RequirePermission("incident.update"),
		actionItemHandler.UpdateActionItem,
	)

	api.GET("/incidents/:id/rca",
		middleware.RequirePermission("incident.read"),
		rcaHandler.GetRCA,
	)
	api.PATCH("/incidents/:id/rca",
		middleware.RequirePermission("incident.update"),
		rcaHandler.UpdateRCA,
	)
	api.POST("/incidents/:id/rca/approve",
		middleware.RequirePermission("incident.update"),
		rcaHandler.ApproveRCA,
	)

	if extraRoutes != nil {
		extraRoutes(api)
	}

	return router, noteHandler, timelineHandler, incidentHandler
}

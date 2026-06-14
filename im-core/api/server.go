package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/integrations/jira"
	"github.com/sprinklr/im-core/internal/authz"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/handler"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/internal/middleware"
	"github.com/sprinklr/im-core/plugins"
	"github.com/sprinklr/im-core/storage"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteRegistrar is a function that can register additional routes onto the
// authenticated /api group. Use this in Sprinklr-specific server wrappers to
// inject routes that belong to the product layer, not im-core.
type RouteRegistrar = handler.RouteRegistrar

type Server struct {
	registry           *engine.PluginRegistry
	db                 *gorm.DB
	workflowCfgPath    string
	formOptionsCfgPath string

	authMiddleware  gin.HandlerFunc
	storageProvider storage.StorageProvider
	routeRegistrar  RouteRegistrar

	eventService interface {
		AddNoteEvent(note *models.Note) error

		AddTimelineEvent(entry *models.TimelineEntry) error
		AddIncidentCreatedEvent(incident *models.Incident) error
		AddIncidentUpdatedEvent(id uuid.UUID) error
		AddStateChangeEvent(id uuid.UUID, from, to, author string) error
	}
	summaryTrigger func(uuid.UUID)
}

// avoid duplicated Claims definitions
type Claims = middleware.Claims

// RequirePermission returns a Gin middleware that enforces a named permission.
// Exposed here so product-layer packages can gate their own routes without
// importing im-core/internal/middleware directly.
var RequirePermission = middleware.RequirePermission

func NewAuthMiddleware(parse middleware.ClaimsParser) gin.HandlerFunc {
	return middleware.AuthMiddleware(parse)
}

func NewServer(db *gorm.DB, wfCfgPath string, formOptionsCfgPath string) *Server {
	registry := engine.NewPluginRegistry()
	return &Server{
		db:                 db,
		registry:           registry,
		workflowCfgPath:    wfCfgPath,
		formOptionsCfgPath: formOptionsCfgPath,
	}
}

/* ---------- Storage --------------- */
func (server *Server) NewStorage() error {
	storageCfg := storage.LoadConfigFromEnv()
	if storageCfg.BucketName != "" {
		storageProvider, err := storage.NewStorageProvider(storageCfg)
		if err != nil {
			return fmt.Errorf("failed to initialize storage provider: %w", err)
		}
		server.SetStorageProvider(storageProvider)
	}
	return nil
}

/* ---------- Plugin Registration ---------- */

func (s *Server) Registry() plugins.PluginRegistry {
	return s.registry
}

func (s *Server) RegisterDefaultPlugins() error {
	jiraPlugin, err := jira.NewJiraPlugin(s.db)
	if err != nil {
		return err
	}
	return s.RegisterTicketingPlugin(jiraPlugin)
}

func (s *Server) RegisterTicketingPlugin(p plugins.TicketingPlugin) error {
	return s.registry.RegisterTicketingPlugin(p)
}

// teammate addition (PagerDuty support)
func (s *Server) RegisterNotifierPlugin(p plugins.NotifierPlugin) error {
	return s.registry.RegisterNotifierPlugin(p)
}

func (s *Server) RegisterServiceDiscoveryPlugin(p plugins.ServiceDiscoveryPlugin) error {
	return s.registry.RegisterServiceDiscoveryPlugin(p)
}

func (s *Server) RegisterGovernanceRule(p plugins.GovernanceRule) error {
	return s.registry.RegisterGovernanceRule(p)
}

func (s *Server) RegisterBridgePlugin(p plugins.BridgePlugin) error {
	return s.registry.RegisterBridgePlugin(p)
}

func (s *Server) RegisterUsersPlugin(p plugins.UsersPlugin) error {
	return s.registry.RegisterUsersPlugin(p)
}

func (s *Server) RegisterDirectoryPlugin(p plugins.DirectoryPlugin) error {
	return s.registry.RegisterDirectoryPlugin(p)
}

func (s *Server) RegisterSummaryPlugin(p plugins.SummaryPlugin) error {
	return s.registry.RegisterSummaryPlugin(p)
}

func (s *Server) SetSummaryDependencies(
	eventService interface {
		AddNoteEvent(note *models.Note) error
		AddTimelineEvent(entry *models.TimelineEntry) error
		AddIncidentCreatedEvent(incident *models.Incident) error
		AddIncidentUpdatedEvent(id uuid.UUID) error
		AddStateChangeEvent(id uuid.UUID, from, to, author string) error
	},
	trigger func(uuid.UUID),
) {
	s.eventService = eventService
	s.summaryTrigger = trigger
}

/* ---------- AUTH + RBAC ---------- */

func (s *Server) SetAuthMiddleware(mw gin.HandlerFunc) {
	s.authMiddleware = mw
}

func (s *Server) SetGroupPermissions(gp map[string][]string) {
	authz.SetGroupPermissions(gp)
}

func (s *Server) SetStorageProvider(provider storage.StorageProvider) {
	s.storageProvider = provider
}

// SetRouteRegistrar injects additional product-layer routes onto /api.
// Call this before Run() or BuildHandler().
func (s *Server) SetRouteRegistrar(r RouteRegistrar) {
	s.routeRegistrar = r
}

/* ---------- INIT ---------- */

func (s *Server) Initialize() error {
	logger.SetDefaultLogger()

	if err := wfconfig.InitWorkflow(s.workflowCfgPath); err != nil {
		return fmt.Errorf("workflow init failed: %w", err)
	}

	if err := wfconfig.InitFormOptions(s.formOptionsCfgPath); err != nil {
		return fmt.Errorf("form options init failed: %w", err)
	}

	if err := engine.Init(s.db); err != nil {
		return fmt.Errorf("engine init failed: %w", err)
	}

	// your safety improvement
	if s.authMiddleware == nil {
		return fmt.Errorf("auth middleware not set")
	}

	return nil
}

// InitializeEngine initializes only the core engine and workflow config without
// requiring auth middleware or form-options. Useful for worker processes that
// need the engine and plugin registry but do not serve HTTP requests.
func (s *Server) InitializeEngine() error {
	logger.SetDefaultLogger()

	if err := wfconfig.InitWorkflow(s.workflowCfgPath); err != nil {
		return fmt.Errorf("workflow init failed: %w", err)
	}

	if err := engine.Init(s.db); err != nil {
		return fmt.Errorf("engine init failed: %w", err)
	}

	return nil
}

func (s *Server) registerSummaryHooks(
	noteHandler interface {
		SetOnNoteCreatedHook(func(*models.Note))
	},
	timelineHandler interface {
		SetOnTimelineCreatedHook(func(*models.TimelineEntry))
	},
	incidentHandler interface {
		SetOnIncidentCreatedHook(func(*models.Incident))
		SetOnIncidentUpdatedHook(func(uuid.UUID))
		SetOnStateChangeHook(func(uuid.UUID, string, string, string))
	},
) {
	if s.eventService == nil || s.summaryTrigger == nil {
		return
	}

	eventService := s.eventService
	trigger := s.summaryTrigger

	noteHandler.SetOnNoteCreatedHook(func(note *models.Note) {
		if err := eventService.AddNoteEvent(note); err != nil {
			slog.Error("failed to add note event", "error", err)
		}
		trigger(note.IncidentID)
	})

	timelineHandler.SetOnTimelineCreatedHook(func(entry *models.TimelineEntry) {
		if err := eventService.AddTimelineEvent(entry); err != nil {
			slog.Error("failed to add timeline event", "error", err)
		}
		trigger(entry.IncidentID)
	})

	incidentHandler.SetOnIncidentCreatedHook(func(incident *models.Incident) {
		if err := eventService.AddIncidentCreatedEvent(incident); err != nil {
			slog.Error("failed to add incident created event", "error", err)
		}
		trigger(incident.ID)
	})

	incidentHandler.SetOnIncidentUpdatedHook(func(id uuid.UUID) {
		if err := eventService.AddIncidentUpdatedEvent(id); err != nil {
			slog.Error("failed to add incident updated event", "error", err)
		}
		trigger(id)
	})

	incidentHandler.SetOnStateChangeHook(func(id uuid.UUID, from, to, author string) {
		if err := eventService.AddStateChangeEvent(id, from, to, author); err != nil {
			slog.Error("failed to add state change event", "error", err)
		}
		trigger(id)
	})
}

/* ---------- RUN ---------- */

// BuildHandler initializes the server and returns the HTTP handler without
// starting a listener. Intended for use in integration tests.
func (s *Server) BuildHandler() (http.Handler, error) {
	if err := s.Initialize(); err != nil {
		return nil, err
	}

	router, noteHandler, timelineHandler, incidentHandler := handler.SetupRouter(
		s.db,
		s.registry,
		s.authMiddleware,
		s.storageProvider,
		s.summaryTrigger,
		s.routeRegistrar,
	)
	s.registerSummaryHooks(noteHandler, timelineHandler, incidentHandler)
	return router, nil
}

func (s *Server) Run() error {
	if err := s.Initialize(); err != nil {
		return err
	}

	router, noteHandler, timelineHandler, incidentHandler := handler.SetupRouter(
		s.db,
		s.registry,
		s.authMiddleware,
		s.storageProvider,
		s.summaryTrigger,
		s.routeRegistrar,
	)

	s.registerSummaryHooks(noteHandler, timelineHandler, incidentHandler)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	return router.Run(":" + port)
}

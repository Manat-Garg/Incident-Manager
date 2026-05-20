package api

import (
	"context"
	"fmt"
	"os"

	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/integrations/jira"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/handler"
	"github.com/sprinklr/im-core/internal/logger"
	"github.com/sprinklr/im-core/plugins"
	"github.com/sprinklr/im-core/workers"
	"gorm.io/gorm"
)

type Server struct {
	registry        *engine.PluginRegistry
	db              *gorm.DB
	workflowCfgPath string
	workers         *workers.WorkerManager
}

func NewServer(db *gorm.DB, wfCfgPath string) *Server {
	registry := engine.NewPluginRegistry()

	server := &Server{
		db:              db,
		registry:        registry,
		workflowCfgPath: wfCfgPath,
		workers:         workers.NewWorkerManager(),
	}
	return server
}

/* ---------- Plugin Registration ---------- */

func (s *Server) Registry() *engine.PluginRegistry {
	return s.registry
}

func (s *Server) RegisterDefaultPlugins() error {
	jiraPlugin, err := jira.NewJiraPlugin(s.db)
	if err != nil {
		return err
	}
	return s.RegisterTicketingPlugin(jiraPlugin)
}

// func (s *Server) RegisterBridgePlugin(p plugins.BridgePlugin) {
// 	s.registry.BridgePlugin = p
// }

// func (s *Server) RegisterRCAProvider(p plugins.RCAProvider) {
// 	s.registry.RCAProvider = p
// }

// func (s *Server) RegisterNotifier(p plugins.NotifierPlugin) {
// 	s.registry.Notifiers = append(s.registry.Notifiers, p)
// }

func (s *Server) RegisterTicketingPlugin(p plugins.TicketingPlugin) error {
	return s.registry.RegisterTicketingPlugin(p)
}

// RegisterBridgePlugin registers a bridge plugin by forwarding to the registry.
func (s *Server) RegisterBridgePlugin(p plugins.BridgePlugin) error {
	return s.registry.RegisterBridgePlugin(p)
}

// func (s *Server) RegisterCustomerContextPlugin(p plugins.CustomerContextPlugin) {
// 	s.registry.CustomerContextPlugin = p
// }

// func (s *Server) RegisterGovernanceRule(r plugins.GovernanceRule) {
// 	s.registry.GovernanceRules[r.Name()] = r
// }

/*-----------Worker Registeration------------*/
// Ability to register default implementations of workers
// Coupling not completely removed but managed to incorporate the encapsulation of core
func (s *Server) RegisterDefaultWorkers() {
	s.workers.Register(
		workers.NewIntegrationWorker(
			s.db,
			s.registry,
		),
	)
}

func (s *Server) RegisterWorker(w workers.Worker) {
	s.workers.Register(w)
}

/* ---------- Run ---------- */

func (s *Server) Run() error {
	logger.SetDefaultLogger()

	if err := wfconfig.InitWorkflow(s.workflowCfgPath); err != nil {
		return fmt.Errorf("workflow init failed: %w", err)
	}

	// Init engine (register models, run migrations)
	if err := engine.Init(s.db); err != nil {
		return fmt.Errorf("engine init failed: %w", err)
	}

	// Setup router
	router := handler.SetupRouter(s.db, s.registry)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	return router.Run(":" + port)
}

func (s *Server) RunWorker(ctx context.Context) error {
	logger.SetDefaultLogger()

	if err := wfconfig.InitWorkflow(s.workflowCfgPath); err != nil {
		return fmt.Errorf("workflow init failed: %w", err)
	}

	if err := engine.Init(s.db); err != nil {
		return fmt.Errorf("engine init failed: %w", err)
	}

	s.workers.StartAll(ctx)

	return nil
}

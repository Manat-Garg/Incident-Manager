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
	coreworkers "github.com/sprinklr/im-core/workers"
	"gorm.io/gorm"
)

type Server struct {
	registry        *engine.PluginRegistry
	db              *gorm.DB
	workflowCfgPath string
}

func NewServer(db *gorm.DB, wfCfgPath string) *Server {
	registry := engine.NewPluginRegistry()
	return &Server{
		db:              db,
		registry:        registry,
		workflowCfgPath: wfCfgPath,
	}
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

func (s *Server) RegisterTicketingPlugin(p plugins.TicketingPlugin) error {
	return s.registry.RegisterTicketingPlugin(p)
}

func (s *Server) RegisterNotifierPlugin(p plugins.NotifierPlugin) error {
	return s.registry.RegisterNotifierPlugin(p)
}

func (s *Server) RegisterBridgePlugin(p plugins.BridgePlugin) error {
	return s.registry.RegisterBridgePlugin(p)
}

func (s *Server) Initialize() error {
	logger.SetDefaultLogger()

	if err := wfconfig.InitWorkflow(s.workflowCfgPath); err != nil {
		return fmt.Errorf("workflow init failed: %w", err)
	}

	if err := engine.Init(s.db); err != nil {
		return fmt.Errorf("engine init failed: %w", err)
	}

	return nil
}

func (s *Server) StartIntegrationWorker(ctx context.Context) {
	worker := coreworkers.NewIntegrationWorker(s.db, s.registry)
	worker.Start(ctx)
}

/* ---------- Run ---------- */

func (s *Server) Run() error {
	if err := s.Initialize(); err != nil {
		return err
	}

	// Setup router
	router := handler.SetupRouter(s.db, s.registry)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	return router.Run(":" + port)
}

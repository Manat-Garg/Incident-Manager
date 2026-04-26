package main

import (
	"fmt"
	"log/slog"
	"os"

	appconfig "github.com/sprinklr/im-core/internal/config"
	"github.com/sprinklr/im-core/internal/database"
	"github.com/sprinklr/im-core/internal/engine"
	"github.com/sprinklr/im-core/internal/handler"
	sprlogger "github.com/sprinklr/im-core/internal/logger"
	wfconfig "github.com/sprinklr/im-core/config"
)

func main() {
	sprlogger.SetDefaultLogger()

	cfg := appconfig.LoadConfig()

	dbConn := database.InitializeDB(cfg.DBUrl)

	if err := engine.Init(dbConn); err != nil {
		slog.Error("Engine initialization failed", "error", err)
		os.Exit(1)
	}

	if err := wfconfig.InitWorkflow("cmd/server/config/sprinklr_workflow.yaml"); err != nil {
		slog.Error("Failed to load workflow config", "error", err)
		os.Exit(1)
	}

	router := handler.SetupRouter(dbConn)

	slog.Info(
		"Server starting",
		"port", cfg.AppPort,
		"health", fmt.Sprintf("http://localhost:%s/healthz", cfg.AppPort),
	)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

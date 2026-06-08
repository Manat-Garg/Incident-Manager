package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	core "github.com/sprinklr/im-core/api"

	"github.com/joho/godotenv"
	"github.com/sprinklr/sprinklr-im/db"
	appAuthz "github.com/sprinklr/sprinklr-im/internal/authz"
	intworker "github.com/sprinklr/sprinklr-im/internal/worker"
	pagerduty "github.com/sprinklr/sprinklr-im/plugins/pagerduty"
	"github.com/sprinklr/sprinklr-im/plugins/teams"
)

func main() {

	// ✅ Load env
	// Load local environment files: prefer .env.local (optional), then load .env.
	// Do not fail when .env.local is missing.
	_ = godotenv.Load(".env.local")
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("failed to load .env:", err)
	}

	// ✅ DB init
	database := db.ConnectDB()

	// Load RBAC/group permissions from env (after .env has been loaded).
	appAuthz.LoadFromEnv()

	// ✅ Workflow config path
	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH is not set")
	}

	// ✅ Form options config path
	formOptionsCfgPath := os.Getenv("FORM_OPTIONS_CONFIG_PATH")
	if formOptionsCfgPath == "" {
		log.Fatal("FORM_OPTIONS_CONFIG_PATH is not set")
	}

	// ✅ Create server
	server := core.NewServer(database, wfCfgPath, formOptionsCfgPath)

	// ✅ Inject RBAC (your feature)
	server.SetGroupPermissions(appAuthz.GroupPermissions)

	// ✅ Register plugins
	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal("failed to register default plugins:", err)
	}

	if err := server.RegisterBridgePlugin(
		teams.NewPlugin(teams.LoadConfigFromEnv()),
	); err != nil {
		log.Fatal("failed to register bridge plugin:", err)
	}

	// ✅ PagerDuty integration (teammate)
	pdPlugin := pagerduty.NewPlugin(pagerduty.LoadConfigFromEnv())
	if err := server.RegisterNotifierPlugin(pdPlugin); err != nil {
		log.Fatal("failed to register pagerduty plugin:", err)
	}

	// ✅ SINGLE initialization point for worker: initialize engine only
	if err := server.InitializeEngine(); err != nil {
		log.Fatal("failed to initialize engine:", err)
	}

	// ✅ Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("worker starting...")

	// Start Jira, Teams, and PagerDuty integration jobs through one resilient worker.
	integrationWorker := intworker.NewIntegrationWorker(database, server.Registry())
	integrationWorker.Start(ctx)
}

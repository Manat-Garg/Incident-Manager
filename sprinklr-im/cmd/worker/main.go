package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	core "github.com/sprinklr/im-core/api"

	"github.com/joho/godotenv"
	"github.com/sprinklr/im-core/workers"

	"github.com/sprinklr/sprinklr-im/db"
	appAuthz "github.com/sprinklr/sprinklr-im/internal/authz"
	sumservice "github.com/sprinklr/sprinklr-im/internal/summary/service"
	sumworker "github.com/sprinklr/sprinklr-im/internal/summary/worker"
	intworker "github.com/sprinklr/sprinklr-im/internal/worker"

	pagerduty "github.com/sprinklr/sprinklr-im/plugins/pagerduty"
	"github.com/sprinklr/sprinklr-im/plugins/summary"
	"github.com/sprinklr/sprinklr-im/plugins/teams"
)

func main() {

	//Load env
	_ = godotenv.Load(".env.local")
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("failed to load .env:", err)
	}

	//DB init
	database := db.ConnectDB()

	//RBAC
	appAuthz.LoadFromEnv()

	//Workflow config
	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH is not set")
	}

	//Create server (form-options not required for worker)
	server := core.NewServer(database, wfCfgPath, "")

	//Inject RBAC (your feature)
	server.SetGroupPermissions(appAuthz.GroupPermissions)

	//Register plugins
	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal(err)
	}

	if err := server.RegisterBridgePlugin(
		teams.NewPlugin(teams.LoadConfigFromEnv()),
	); err != nil {
		log.Fatal(err)
	}

	if err := server.RegisterSummaryPlugin(
		summary.NewPlugin(),
	); err != nil {
		log.Fatal(err)
	}

	pd := pagerduty.NewPlugin(pagerduty.LoadConfigFromEnv())
	if err := server.RegisterNotifierPlugin(pd); err != nil {
		log.Fatal(err)
	}

	//Init engine
	if err := server.InitializeEngine(); err != nil {
		log.Fatal(err)
	}

	//Summary setup
	summaryService := sumservice.NewSummaryService(database, server.Registry())
	summaryWorker := sumworker.NewSummaryWorker(summaryService)

	//Jira polling worker
	jiraPollWorker := sumworker.NewJiraPollWorker(
		database,
		server.Registry(),
		summaryWorker,
	)

	teamsPollWorker := sumworker.NewTeamsPollWorker(
		database,
		server.Registry(),
		summaryWorker,
	)

	refreshWorker := sumworker.NewRefreshWorker(
		database,
		summaryWorker,
	)

	//Integration worker
	integrationWorker := intworker.NewIntegrationWorker(
		database,
		server.Registry(),
	)

	//graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("worker starting...")

	// Worker manager (CRITICAL FIX)
	manager := workers.NewWorkerManager()

	manager.Register(integrationWorker)
	manager.Register(jiraPollWorker)
	manager.Register(teamsPollWorker)
	manager.Register(refreshWorker)

	manager.StartAll(ctx)
}

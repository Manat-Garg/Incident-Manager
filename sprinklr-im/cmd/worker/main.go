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
	pagerduty "github.com/sprinklr/sprinklr-im/plugins/pagerduty"
	"github.com/sprinklr/sprinklr-im/plugins/teams"
	sprinklrWorkers "github.com/sprinklr/sprinklr-im/workers"
)

func main() {

	// Load env
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load .env:", err)
	}

	// DB init
	database := db.ConnectDB()

	// Workflow config path
	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH not set")
	}

	// Server (used only for registry/plugins)
	server := core.NewServer(database, wfCfgPath)

	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal("failed to register default plugins:", err)
	}

	if err := server.RegisterBridgePlugin(
		teams.NewPlugin(teams.LoadConfigFromEnv()),
	); err != nil {
		log.Fatal("failed to register bridge plugin:", err)
	}

	// Register PagerDuty notifier so this worker process can also send PD alerts
	pdCfg := pagerduty.LoadConfigFromEnv()
	pdPlugin := pagerduty.NewPlugin(pdCfg)
	if err := server.RegisterNotifierPlugin(pdPlugin); err != nil {
		log.Fatal("failed to register pagerduty plugin:", err)
	}

	if err := server.Initialize(); err != nil {
		log.Fatal("failed to initialize server:", err)
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("worker starting...")

	// Start PagerDuty on-call notifier (runs concurrently)
	go sprinklrWorkers.NewOnCallNotifier(database, pdPlugin).Start(ctx)

	// Start worker
	server.StartIntegrationWorker(ctx)
}

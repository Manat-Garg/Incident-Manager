package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	core "github.com/sprinklr/im-core/api"
	"github.com/sprinklr/im-core/workers"

	"github.com/sprinklr/sprinklr-im/db"
	"github.com/sprinklr/sprinklr-im/plugins/teams"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	database := db.ConnectDB()

	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH not set")
	}
	server := core.NewServer(
		database,
		wfCfgPath,
	)

	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal(err)
	}

	if err := server.RegisterBridgePlugin(
		teams.NewPlugin(teams.LoadConfigFromEnv()),
	); err != nil {
		log.Fatal(err)
	}
	server.RegisterWorker(
		workers.NewIntegrationWorker(
			database,
			server.Registry(),
		),
	)
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := server.RunWorker(ctx); err != nil {
		log.Fatal(err)
	}
}

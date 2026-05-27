package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	core "github.com/sprinklr/im-core/api"
	"github.com/sprinklr/sprinklr-im/db"
	"github.com/sprinklr/sprinklr-im/plugins/teams"
)

func main() {

	// Load local environment files (prefer .env.local for developer secrets).
	if err := godotenv.Load(".env.local", ".env"); err != nil {
		log.Fatal(err)
	}

	// DB connection
	dbConn := db.ConnectDB()

	// Workflow config path
	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH not set")
	}

	// Create server
	server := core.NewServer(dbConn, wfCfgPath)

	// Register default plugins
	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal(err)
	}

	if err := server.RegisterBridgePlugin(
		teams.NewPlugin(teams.LoadConfigFromEnv()),
	); err != nil {
		log.Fatalf("failed to register Teams plugin: %v", err)
	}

	// Run server
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

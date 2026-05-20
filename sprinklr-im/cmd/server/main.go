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

	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}
	db := db.ConnectDB()

	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH not set")
	}

	server := core.NewServer(db, wfCfgPath)
	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal(err)
	}
	server.RegisterBridgePlugin(teams.NewPlugin(teams.LoadConfigFromEnv()))

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

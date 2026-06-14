package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"

	core "github.com/sprinklr/im-core/api"
	appAuth "github.com/sprinklr/sprinklr-im/internal/auth"
	appAuthz "github.com/sprinklr/sprinklr-im/internal/authz"
	"github.com/sprinklr/sprinklr-im/internal/customer"

	"github.com/google/uuid"
	"github.com/sprinklr/sprinklr-im/db"
	"github.com/sprinklr/sprinklr-im/plugins/directory"
	"github.com/sprinklr/sprinklr-im/plugins/governance"
	"github.com/sprinklr/sprinklr-im/plugins/pagerduty"
	"github.com/sprinklr/sprinklr-im/plugins/summary"
	"github.com/sprinklr/sprinklr-im/plugins/teams"

	summaryservice "github.com/sprinklr/sprinklr-im/internal/summary/service"
	summaryworker "github.com/sprinklr/sprinklr-im/internal/summary/worker"
)

func main() {

	// Load env (better version with priority)
	// Load local environment files: prefer .env.local (optional), then load .env.
	// Do not fail when .env.local is missing (common for developers).
	_ = godotenv.Load(".env.local")
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	// DB connection (use teammate naming)
	dbConn := db.ConnectDB()

	// Customer store — migrate table and register routes
	customerStore := customer.NewStore(dbConn)
	if err := customerStore.Migrate(); err != nil {
		log.Fatalf("customer migration failed: %v", err)
	}
	customerHandler := customer.NewHandler(customerStore)

	// Load RBAC/group permissions from env (after .env has been loaded).
	appAuthz.LoadFromEnv()

	// Workflow config
	wfCfgPath := os.Getenv("WORKFLOW_CONFIG_PATH")
	if wfCfgPath == "" {
		log.Fatal("WORKFLOW_CONFIG_PATH not set")
	}

	// Form options config
	formOptionsCfgPath := os.Getenv("FORM_OPTIONS_CONFIG_PATH")
	if formOptionsCfgPath == "" {
		log.Fatal("FORM_OPTIONS_CONFIG_PATH not set")
	}

	// IMPORTANT: Initialize OIDC once (your fix)
	if err := appAuth.InitOIDCProvider(context.Background()); err != nil {
		log.Fatal(err)
	}

	// Create server
	server := core.NewServer(dbConn, wfCfgPath, formOptionsCfgPath)

	// Register Sprinklr-specific customer routes
	server.SetRouteRegistrar(customerHandler.RegisterRoutes)

	// Initialize Teams plugin once, register for both bridge and user search
	teamsPlugin := teams.NewPlugin(teams.LoadConfigFromEnv())

	if err := server.RegisterBridgePlugin(teamsPlugin); err != nil {
		log.Fatalf("failed to register Teams bridge plugin: %v", err)
	}

	if err := server.RegisterUsersPlugin(teamsPlugin); err != nil {
		log.Fatalf("failed to register users plugin: %v", err)
	}

	directoryCfg := directory.LoadConfigFromEnv()
	if err := server.RegisterDirectoryPlugin(directory.NewPlugin(directoryCfg)); err != nil {
		log.Fatalf("failed to register directory plugin: %v", err)
	}

	// Inject AUTH middleware (your key feature)
	server.SetAuthMiddleware(core.NewAuthMiddleware(func(token string) (*core.Claims, error) {
		claims, err := appAuth.ParseEntraClaims(token)
		if err != nil {
			return nil, err
		}
		return &core.Claims{
			OID:    claims.OID,
			Email:  claims.Email,
			Name:   claims.Name,
			Groups: claims.Groups,
		}, nil
	}))

	// Inject RBAC
	server.SetGroupPermissions(appAuthz.GroupPermissions)

	// Initialize storage provider
	if err := server.NewStorage(); err != nil {
		log.Fatal(err)
	}
	// Summary system setup
	eventService := summaryservice.NewEventService(dbConn)
	summaryService := summaryservice.NewSummaryService(dbConn, server.Registry())
	summaryWorker := summaryworker.NewSummaryWorker(summaryService)
	// Wire summary dependencies into im-core
	server.SetSummaryDependencies(
		eventService,
		func(id uuid.UUID) {
			summaryWorker.Trigger(id)
		},
	)

	// Register plugins
	if err := server.RegisterDefaultPlugins(); err != nil {
		log.Fatal(err)
	}

	if err := server.RegisterSummaryPlugin(
		summary.NewPlugin(),
	); err != nil {
		log.Fatalf("failed to register summary plugin: %v", err)
	}

	pdPlugin := pagerduty.NewPlugin(pagerduty.LoadConfigFromEnv())
	if err := server.RegisterServiceDiscoveryPlugin(pdPlugin); err != nil {
		log.Fatalf("failed to register PagerDuty service discovery plugin: %v", err)
	}

	if err := server.RegisterGovernanceRule(governance.NewCustomRule()); err != nil {
		log.Fatalf("failed to register governance rule: %v", err)
	}

	if err := server.RegisterNotifierPlugin(
		pagerduty.NewPlugin(pagerduty.LoadConfigFromEnv()),
	); err != nil {
		log.Fatalf("failed to register PagerDuty plugin: %v", err)
	}

	// Run server (this internally calls Initialize())
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

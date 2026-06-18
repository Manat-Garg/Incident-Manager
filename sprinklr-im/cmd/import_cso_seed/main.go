package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/sprinklr-im/db"
	"github.com/sprinklr/sprinklr-im/internal/importcso"
	"gorm.io/gorm"
)

func main() {
	csvPath := flag.String("csv", "", "required path to CSV file")
	mode := flag.String("mode", "validate", "validate | import | reimport")
	dryRun := flag.Bool("dry-run", false, "boolean, no DB writes")
	strict := flag.Bool("strict", false, "boolean, fail row on unmappable values instead of warning fallback")
	demoMode := flag.Bool("demo-mode", false, "boolean, synthesize missing demo-friendly data")
	limit := flag.Int("limit", 0, "optional max rows to process")
	importBotUUID := flag.String("import-bot-uuid", "", "UUID used for created_by and synthetic stakeholders")
	batchID := flag.String("batch-id", "", "optional import batch ID; generate UUID if missing")
	commentsLimit := flag.Int("comments-limit", 5, "default 5, max comments imported per incident")
	flag.Parse()

	if *csvPath == "" {
		fmt.Fprintln(os.Stderr, "usage: import_cso_seed --csv <path> [--mode validate|import|reimport] ...")
		os.Exit(1)
	}

	if *mode != "validate" && *mode != "import" && *mode != "reimport" {
		log.Fatalf("invalid mode %q; expected validate, import, or reimport", *mode)
	}

	if *importBotUUID == "" {
		log.Fatal("--import-bot-uuid is required")
	}
	botUUID, err := uuid.Parse(*importBotUUID)
	if err != nil {
		log.Fatalf("invalid --import-bot-uuid: %v", err)
	}

	// Load env (same pattern as other commands)
	_ = godotenv.Load(".env.local")
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	var dbConn *gorm.DB
	if !*dryRun && *mode != "validate" {
		dbConn = db.ConnectDB()
		if err := dbConn.AutoMigrate(
			&models.Incident{},
			&models.Ticket{},
			&models.StateTiming{},
			&models.TimelineEntry{},
			&models.Note{},
			&models.RCA{},
			&models.ActionItem{},
			&models.IncidentStakeholder{},
			&models.ImportantURL{},
			&models.Bridge{},
		); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
	}

	opts := importcso.ImportOptions{
		Mode:          *mode,
		DryRun:        *dryRun,
		Strict:        *strict,
		DemoMode:      *demoMode,
		Limit:         *limit,
		JiraBaseURL:   os.Getenv("JIRA_BASE_URL"),
		ImportBotUUID: botUUID,
		BatchID:       *batchID,
		CommentsLimit: *commentsLimit,
	}

	summary, err := importcso.Import(dbConn, *csvPath, opts)
	if err != nil {
		log.Fatalf("import failed: %v", err)
	}

	if summary.Failed > 0 {
		os.Exit(1)
	}
}

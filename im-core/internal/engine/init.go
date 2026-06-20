package engine

import (
	"github.com/sprinklr/im-core/internal/database"
	"github.com/sprinklr/im-core/models"

	"gorm.io/gorm"
)

// Init registers core engine models and runs migrations.
func Init(db *gorm.DB) error {
	database.RegisterModels(
		&models.Incident{},
		&models.Ticket{},
		&models.ActionItem{},
		&models.TimelineEntry{},
		&models.Bridge{},
		&models.IntegrationJob{},
		&models.AuditLog{},
		&models.Attachment{},
		&models.ImportantURL{},
		&models.StateTiming{},
		&models.Note{},
		&models.ContextEvent{},
		&models.Summary{},
		&models.SummaryCursor{},
		&models.IncidentStakeholder{},
		&models.RCA{},
		&models.ApprovalLevel{},
		&models.RCALevelApproval{},
	)
	return database.Migrate(db)
}

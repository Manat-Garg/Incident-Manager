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
		// in future:
		// &models.IncidentAuditLog{},
		// &models.IncidentTiming{},
	)
	return database.Migrate(db)
}

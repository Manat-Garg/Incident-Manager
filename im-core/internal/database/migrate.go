package database

import (
	"fmt"

	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	// GORM's AutoMigrate emits ALTER TABLE ... ADD CONSTRAINT FK ... statements
	// that fail intermittently on PostgreSQL when the constraint validation scan
	// runs before the referenced table is fully visible in the same transaction.
	// None of the models here rely on DB-enforced FKs for correctness — referential
	// integrity is enforced at the application layer. We therefore disable FK
	// constraint creation during migration only, using a short-lived dedicated
	// connection that is explicitly closed after migration completes.
	migrateDB, err := gorm.Open(db.Dialector, &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return err
	}
	sqlDB, err := migrateDB.DB()
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	migrator := migrateDB.Migrator()

	if err := migrateDB.AutoMigrate(registeredModels...); err != nil {
		return err
	}

	if !migrator.HasColumn(&models.Note{}, "author_id") {
		if err := migrateDB.Exec("ALTER TABLE incident_notes ADD COLUMN IF NOT EXISTS author_id TEXT").Error; err != nil {
			return fmt.Errorf("add author_id column to incident_notes: %w", err)
		}
	}
	if !migrator.HasColumn(&models.Note{}, "author_email") {
		if err := migrateDB.Exec("ALTER TABLE incident_notes ADD COLUMN IF NOT EXISTS author_email TEXT").Error; err != nil {
			return fmt.Errorf("add author_email column to incident_notes: %w", err)
		}
	}
	if !migrator.HasColumn(&models.Note{}, "author_display_name") {
		if err := migrateDB.Exec("ALTER TABLE incident_notes ADD COLUMN IF NOT EXISTS author_display_name TEXT").Error; err != nil {
			return fmt.Errorf("add author_display_name column to incident_notes: %w", err)
		}
	}

	if migrator.HasTable(&models.ImportantURL{}) && migrator.HasColumn(&models.ImportantURL{}, "name") {
		if err := migrateDB.Exec("UPDATE important_urls SET title = name WHERE title = '' AND name IS NOT NULL AND name != ''").Error; err != nil {
			return fmt.Errorf("backfill important_urls title from name: %w", err)
		}
	}

	return nil
}

package database

import (
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {

	migrator := db.Migrator()

	if !migrator.HasColumn(&models.Note{}, "author_id") {
		db.Exec("ALTER TABLE incident_notes ADD COLUMN IF NOT EXISTS author_id TEXT")
	}
	if !migrator.HasColumn(&models.Note{}, "author_email") {
		db.Exec("ALTER TABLE incident_notes ADD COLUMN IF NOT EXISTS author_email TEXT")
	}
	if !migrator.HasColumn(&models.Note{}, "author_display_name") {
		db.Exec("ALTER TABLE incident_notes ADD COLUMN IF NOT EXISTS author_display_name TEXT")
	}

	if err := db.AutoMigrate(registeredModels...); err != nil {
		return err
	}

	db.Exec("UPDATE important_urls SET title = name WHERE title = '' AND name IS NOT NULL AND name != ''")

	return nil
}

package database

import "gorm.io/gorm"

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(registeredModels...); err != nil {
		return err
	}

	// Backfill title from name column if it exists (ImportantURL renamed Name → Title).
	// Safe to run on every startup; does nothing if title is already populated or name column is gone.
	db.Exec("UPDATE important_urls SET title = name WHERE title = '' AND name IS NOT NULL AND name != ''")

	return nil
}

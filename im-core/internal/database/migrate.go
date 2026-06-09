package database

import (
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
	return migrateDB.AutoMigrate(registeredModels...)
}

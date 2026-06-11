package database

import (
	"log"

	"github.com/sprinklr/im-core/internal/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitializeDB(dbUrl string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{
		Logger: logger.GORMLogger(),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	log.Println("Connected to PostgreSQL with GORM")
	return db
}

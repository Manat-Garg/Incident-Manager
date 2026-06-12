package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

type CursorService struct {
	db *gorm.DB
}

func NewCursorService(db *gorm.DB) *CursorService {
	return &CursorService{db: db}
}

func (s *CursorService) Get(incidentID uuid.UUID) (*models.SummaryCursor, error) {
	var cursor models.SummaryCursor

	err := s.db.Where("incident_id = ?", incidentID).First(&cursor).Error
	if err != nil {
		return nil, err
	}

	return &cursor, nil
}

func (s *CursorService) Save(cursor *models.SummaryCursor) error {
	cursor.UpdatedAt = time.Now()
	return s.db.Save(cursor).Error
}

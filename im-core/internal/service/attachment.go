package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/storage"
	"gorm.io/gorm"
)

type AttachmentService struct {
	db      *gorm.DB
	storage storage.StorageProvider
}

func NewAttachmentService(db *gorm.DB, storage storage.StorageProvider) *AttachmentService {
	return &AttachmentService{
		db:      db,
		storage: storage,
	}
}

func generateObjectKey(incidentID uuid.UUID, attachmentID uuid.UUID, filename string) string {
	return fmt.Sprintf("incidents/%s/%s-%s", incidentID, attachmentID, filename)
}

type UploadAttachmentInput struct {
	IncidentID  uuid.UUID
	FileName    string
	ContentType string
	FileSize    int64
	UploadedBy  uuid.UUID
	Reader      io.Reader
}

func (s *AttachmentService) UploadAttachment(ctx context.Context, input UploadAttachmentInput) (*models.Attachment, error) {
	if s.storage == nil {
		return nil, errors.New("storage provider not configured")
	}

	attachmentID := uuid.New()
	objectKey := generateObjectKey(input.IncidentID, attachmentID, input.FileName)

	slog.InfoContext(ctx,
		"service: uploading to storage",
		"incident_id", input.IncidentID,
		"attachment_id", attachmentID,
		"object_key", objectKey,
		"file_name", input.FileName,
		"content_type", input.ContentType,
		"file_size", input.FileSize,
	)

	if err := s.storage.Upload(ctx, objectKey, input.Reader, input.ContentType); err != nil {
		slog.ErrorContext(ctx,
			"service: storage upload failed",
			"object_key", objectKey,
			"error", err,
		)
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	slog.InfoContext(ctx,
		"service: storage upload complete, persisting metadata",
		"object_key", objectKey,
		"attachment_id", attachmentID,
	)

	attachment := &models.Attachment{
		ID:          attachmentID,
		IncidentID:  input.IncidentID,
		FileName:    input.FileName,
		ObjectKey:   objectKey,
		ContentType: input.ContentType,
		FileSize:    input.FileSize,
		UploadedBy:  input.UploadedBy,
	}

	if err := s.db.WithContext(ctx).Create(attachment).Error; err != nil {
		return nil, fmt.Errorf("failed to persist attachment metadata: %w", err)
	}

	return attachment, nil
}

type DownloadResult struct {
	Attachment  *models.Attachment
	Reader      io.ReadCloser
	ContentType string
	FileName    string
}

func (s *AttachmentService) DownloadAttachment(ctx context.Context, id uuid.UUID) (*DownloadResult, error) {
	if s.storage == nil {
		return nil, errors.New("storage provider not configured")
	}

	var attachment models.Attachment
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&attachment).Error; err != nil {
		slog.ErrorContext(ctx,
			"service: metadata lookup failed",
			"attachment_id", id,
			"error", err,
		)
		return nil, fmt.Errorf("failed to retrieve attachment metadata: %w", err)
	}

	slog.InfoContext(ctx,
		"service: fetching from storage",
		"attachment_id", id,
		"object_key", attachment.ObjectKey,
		"file_name", attachment.FileName,
	)

	reader, err := s.storage.Download(ctx, attachment.ObjectKey)
	if err != nil {
		slog.ErrorContext(ctx,
			"service: storage download failed",
			"object_key", attachment.ObjectKey,
			"error", err,
		)
		return nil, fmt.Errorf("failed to fetch file from storage: %w", err)
	}

	slog.InfoContext(ctx,
		"service: storage download complete",
		"object_key", attachment.ObjectKey,
	)

	return &DownloadResult{
		Attachment:  &attachment,
		Reader:      reader,
		ContentType: attachment.ContentType,
		FileName:    attachment.FileName,
	}, nil
}

func (s *AttachmentService) DeleteAttachment(ctx context.Context, id uuid.UUID) error {
	if s.storage == nil {
		return errors.New("storage provider not configured")
	}

	var attachment models.Attachment
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&attachment).Error; err != nil {
		slog.ErrorContext(ctx,
			"service: metadata lookup failed for delete",
			"attachment_id", id,
			"error", err,
		)
		return fmt.Errorf("failed to retrieve attachment metadata: %w", err)
	}

	slog.InfoContext(ctx,
		"service: deleting from storage",
		"attachment_id", id,
		"object_key", attachment.ObjectKey,
	)

	if err := s.storage.Delete(ctx, attachment.ObjectKey); err != nil {
		slog.ErrorContext(ctx,
			"service: storage delete failed",
			"object_key", attachment.ObjectKey,
			"error", err,
		)
		return fmt.Errorf("failed to delete file from storage: %w", err)
	}

	slog.InfoContext(ctx,
		"service: storage delete complete, removing metadata",
		"object_key", attachment.ObjectKey,
	)

	if err := s.db.WithContext(ctx).Delete(&models.Attachment{}, "id = ?", id).Error; err != nil {
		slog.ErrorContext(ctx,
			"service: metadata delete failed",
			"attachment_id", id,
			"error", err,
		)
		return fmt.Errorf("failed to delete attachment metadata: %w", err)
	}

	slog.InfoContext(ctx,
		"service: attachment fully deleted",
		"attachment_id", id,
	)

	return nil
}

func (s *AttachmentService) ListAttachments(ctx context.Context, incidentID uuid.UUID) ([]models.Attachment, error) {
	var attachments []models.Attachment
	if err := s.db.WithContext(ctx).Where("incident_id = ?", incidentID).Order("created_at desc").Find(&attachments).Error; err != nil {
		return nil, err
	}
	return attachments, nil
}

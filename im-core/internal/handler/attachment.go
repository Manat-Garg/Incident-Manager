package handler

import (
	"io"
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/service"
)

type AttachmentHandler struct {
	attachmentService *service.AttachmentService
}

func NewAttachmentHandler(attachmentService *service.AttachmentService) *AttachmentHandler {
	return &AttachmentHandler{
		attachmentService: attachmentService,
	}
}

func (h *AttachmentHandler) UploadAttachment(c *gin.Context) {
	id := c.Param("id")
	incidentID, err := uuid.Parse(id)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"upload attachment: invalid incident ID",
			"incident_id_raw", id,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"upload attachment: missing file",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file in request"})
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = http.DetectContentType(nil)
		ext := filepath.Ext(header.Filename)
		switch ext {
		case ".pdf":
			contentType = "application/pdf"
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".txt":
			contentType = "text/plain"
		default:
			contentType = "application/octet-stream"
		}
	}

	uploadedBy := extractUserID(c)

	slog.InfoContext(c.Request.Context(),
		"upload attachment: started",
		"incident_id", incidentID,
		"file_name", header.Filename,
		"content_type", contentType,
		"file_size", header.Size,
		"uploaded_by", uploadedBy,
	)

	result, err := h.attachmentService.UploadAttachment(c.Request.Context(), service.UploadAttachmentInput{
		IncidentID:  incidentID,
		FileName:    header.Filename,
		ContentType: contentType,
		FileSize:    header.Size,
		UploadedBy:  uploadedBy,
		Reader:      file,
	})
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"upload attachment: failed",
			"incident_id", incidentID,
			"file_name", header.Filename,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload attachment"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"upload attachment: success",
		"incident_id", incidentID,
		"attachment_id", result.ID,
		"object_key", result.ObjectKey,
		"file_name", result.FileName,
		"file_size", result.FileSize,
	)

	c.JSON(http.StatusCreated, gin.H{
		"id":           result.ID,
		"incident_id":  result.IncidentID,
		"file_name":    result.FileName,
		"content_type": result.ContentType,
		"size":         result.FileSize,
		"uploaded_at":  result.CreatedAt,
		"uploaded_by":  result.UploadedBy,
	})
}

func (h *AttachmentHandler) ListAttachments(c *gin.Context) {
	id := c.Param("id")
	incidentID, err := uuid.Parse(id)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"list attachments: invalid incident ID",
			"incident_id_raw", id,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID format"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"list attachments: started",
		"incident_id", incidentID,
	)

	attachments, err := h.attachmentService.ListAttachments(c.Request.Context(), incidentID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"list attachments: failed",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list attachments"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"list attachments: success",
		"incident_id", incidentID,
		"count", len(attachments),
	)

	items := make([]gin.H, 0, len(attachments))
	for _, att := range attachments {
		items = append(items, gin.H{
			"id":           att.ID,
			"incident_id":  att.IncidentID,
			"file_name":    att.FileName,
			"content_type": att.ContentType,
			"size":         att.FileSize,
			"uploaded_at":  att.CreatedAt,
			"uploaded_by":  att.UploadedBy,
		})
	}

	c.JSON(http.StatusOK, gin.H{"attachments": items})
}

func (h *AttachmentHandler) DownloadAttachment(c *gin.Context) {
	id := c.Param("id")
	attachmentID, err := uuid.Parse(id)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"download attachment: invalid ID",
			"attachment_id_raw", id,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment ID format"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"download attachment: started",
		"attachment_id", attachmentID,
	)

	result, err := h.attachmentService.DownloadAttachment(c.Request.Context(), attachmentID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"download attachment: failed",
			"attachment_id", attachmentID,
			"error", err,
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "attachment not found"})
		return
	}
	defer result.Reader.Close()

	slog.InfoContext(c.Request.Context(),
		"download attachment: streaming",
		"attachment_id", attachmentID,
		"file_name", result.FileName,
		"content_type", result.ContentType,
		"object_key", result.Attachment.ObjectKey,
	)

	c.Header("Content-Disposition", "attachment; filename=\""+result.FileName+"\"")
	c.Header("Content-Type", result.ContentType)
	c.Header("Content-Length", "")

	if _, err := io.Copy(c.Writer, result.Reader); err != nil {
		slog.ErrorContext(c.Request.Context(),
			"download attachment: stream failed",
			"attachment_id", attachmentID,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to stream file"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"download attachment: complete",
		"attachment_id", attachmentID,
	)
}

func (h *AttachmentHandler) DeleteAttachment(c *gin.Context) {
	id := c.Param("id")
	attachmentID, err := uuid.Parse(id)
	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"delete attachment: invalid ID",
			"attachment_id_raw", id,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment ID format"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"delete attachment: started",
		"attachment_id", attachmentID,
	)

	if err := h.attachmentService.DeleteAttachment(c.Request.Context(), attachmentID); err != nil {
		slog.ErrorContext(c.Request.Context(),
			"delete attachment: failed",
			"attachment_id", attachmentID,
			"error", err,
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "attachment not found"})
		return
	}

	slog.InfoContext(c.Request.Context(),
		"delete attachment: success",
		"attachment_id", attachmentID,
	)

	c.Status(http.StatusNoContent)
}

func extractUserID(c *gin.Context) uuid.UUID {
	userID, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil
	}
	if id, ok := userID.(uuid.UUID); ok {
		return id
	}
	if str, ok := userID.(string); ok {
		if parsed, err := uuid.Parse(str); err == nil {
			return parsed
		}
	}
	return uuid.Nil
}

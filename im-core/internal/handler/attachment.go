package handler

import (
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/service"
)

var maxUploadSize = int64(10 << 20) // 10 MB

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

	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxUploadSize,
	)
	file, header, err := c.Request.FormFile("file")

	if header.Size > maxUploadSize {
		slog.ErrorContext(c.Request.Context(),
			"upload attachment: file too large",
			"incident_id", incidentID,
			"file_name", header.Filename,
			"file_size", header.Size,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large"})
		return
	}

	if err != nil {
		slog.ErrorContext(c.Request.Context(),
			"upload attachment: missing file",
			"incident_id", incidentID,
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file in request"})
		return
	}
	defer func() { _ = file.Close() }()

	// Security: Never trust client-supplied Content-Type.
	// Use server-side content sniffing as the authoritative source.
	// http.DetectContentType reads at most 512 bytes from the file.
	// multipart.File implements io.ReadSeeker, so we seek back after sniffing.
	sniffBuf := make([]byte, 512)
	n, _ := io.ReadFull(file, sniffBuf)
	contentType := http.DetectContentType(sniffBuf[:n])
	if _, seekErr := file.Seek(0, io.SeekStart); seekErr != nil {
		slog.ErrorContext(c.Request.Context(),
			"upload attachment: failed to reset file reader after sniffing",
			"incident_id", incidentID,
			"error", seekErr,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process file"})
		return
	}

	// If sniffing returns the generic binary type, fall back to
	// extension-based detection. This is safer than trusting the client.
	if contentType == "application/octet-stream" {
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
	defer func() { _ = result.Reader.Close() }()

	slog.InfoContext(c.Request.Context(),
		"download attachment: streaming",
		"attachment_id", attachmentID,
		"file_name", result.FileName,
		"content_type", result.ContentType,
		"object_key", result.Attachment.ObjectKey,
	)

	// Security: Build Content-Disposition using mime.FormatMediaType to
	// prevent header injection. This properly escapes quotes, semicolons,
	// and other dangerous characters per RFC 2045 / RFC 6266.
	//
	// We provide both "filename" (ASCII-safe fallback) and "filename*"
	// (UTF-8, RFC 5987) so all browsers handle unicode correctly.
	safeName := filepath.Base(result.FileName)
	cdParams := map[string]string{
		"filename": safeName,
	}
	// Add filename* (RFC 5987) when the name contains non-ASCII characters.
	// Browsers that support RFC 6266 will prefer filename* over filename.
	quoted := strconv.QuoteToASCII(safeName)
	if quoted[1:len(quoted)-1] != safeName {
		cdParams["filename*"] = "UTF-8''" + url.PathEscape(safeName)
	}
	cdValue := mime.FormatMediaType("attachment", cdParams)
	if cdValue == "" {
		// FormatMediaType returns empty string on malformed params.
		// Fall back to a safe ASCII-only header.
		cdValue = "attachment; filename=\"attachment\""
	}

	c.Header("Content-Disposition", cdValue)
	c.Header("Content-Type", result.ContentType)
	c.Header("Content-Length", strconv.FormatInt(result.Attachment.FileSize, 10))

	if _, err := io.Copy(c.Writer, result.Reader); err != nil {
		// Streaming has already begun, so headers and partial body
		// may have been sent to the client. We cannot return a JSON
		// error response at this point — the HTTP response is already
		// in progress. Log the failure and abort the connection.
		slog.ErrorContext(c.Request.Context(),
			"download attachment: stream failed (response already committed)",
			"attachment_id", attachmentID,
			"error", err,
		)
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

import { useCallback, useRef, useState } from "react";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import { Attachment } from "../../../../types/attachment";
import { uploadAttachment, deleteAttachment, downloadAttachment } from "../../../../api/endpoints/attachments";

type AttachmentsSectionProps = {
  incidentId: string;
  attachments: Attachment[];
  loading: boolean;
  onRefresh: () => void;
};

type ActionState = {
  type: "download" | "delete";
  attachmentId: string;
};

function getFileTypeLabel(filename: string): string {
  const ext = filename.split(".").pop()?.toLowerCase() ?? "";
  const typeMap: Record<string, string> = {
    pdf: "PDF",
    png: "IMG",
    jpg: "IMG",
    jpeg: "IMG",
    gif: "IMG",
    svg: "IMG",
    webp: "IMG",
    csv: "CSV",
    json: "JSON",
    xml: "XML",
    yaml: "YML",
    yml: "YML",
    txt: "TXT",
    log: "LOG",
    md: "MD",
    zip: "ZIP",
    tar: "TAR",
    gz: "GZ",
    doc: "DOC",
    docx: "DOC",
    xls: "XLS",
    xlsx: "XLS",
    ppt: "PPT",
    pptx: "PPT",
  };
  return typeMap[ext] ?? "FILE";
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(1024));
  const value = bytes / Math.pow(1024, i);
  return `${value.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

function formatDate(dateStr: string): string {
  if (!dateStr) return "";
  try {
    return new Date(dateStr).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  } catch {
    return "";
  }
}

function buildTooltip(attachment: Attachment): string {
  const parts = [attachment.file_name];
  if (attachment.size > 0) {
    parts.push(formatFileSize(attachment.size));
  }
  if (attachment.uploaded_at) {
    parts.push(formatDate(attachment.uploaded_at));
  }
  return parts.join("  ·  ");
}

export default function AttachmentsSection({
  incidentId,
  attachments,
  loading,
  onRefresh,
}: AttachmentsSectionProps) {
  const canEdit = useCan(INCIDENT_UPDATE);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [uploadingFiles, setUploadingFiles] = useState<Set<string>>(new Set());
  const [actionState, setActionState] = useState<ActionState | null>(null);
  const [error, setError] = useState<string | null>(null);

  const isActionInProgress = useCallback(
    (attachmentId: string, type: "download" | "delete") => {
      return actionState?.attachmentId === attachmentId && actionState?.type === type;
    },
    [actionState]
  );

  const handleDownload = useCallback(
    async (attachment: Attachment) => {
      setActionState({ type: "download", attachmentId: attachment.id });
      try {
        const blob = await downloadAttachment(attachment.id);
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement("a");
        a.href = url;
        a.download = attachment.file_name;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
      } catch {
        setError("Failed to download file. Please try again.");
      } finally {
        setActionState(null);
      }
    },
    []
  );

  const handleUpload = useCallback(
    async (file: File) => {
      setUploadingFiles((prev) => new Set(prev).add(file.name));
      try {
        await uploadAttachment(incidentId, file);
        await onRefresh();
      } catch (err) {
        const message = err instanceof Error ? err.message : "Upload failed";
        setError(`Failed to upload "${file.name}": ${message}`);
      } finally {
        setUploadingFiles((prev) => {
          const next = new Set(prev);
          next.delete(file.name);
          return next;
        });
      }
    },
    [incidentId, onRefresh]
  );

  const handleFileSelect = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setError(null);
      const files = e.target.files;
      if (!files || files.length === 0) return;
      Array.from(files).forEach((file) => {
        if (!uploadingFiles.has(file.name)) {
          handleUpload(file);
        }
      });
      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }
    },
    [handleUpload, uploadingFiles]
  );

  const handleRemove = useCallback(
    async (attachment: Attachment) => {
      setActionState({ type: "delete", attachmentId: attachment.id });
      try {
        await deleteAttachment(attachment.id);
        await onRefresh();
      } catch (err) {
        const message = err instanceof Error ? err.message : "Delete failed";
        setError(`Failed to delete "${attachment.file_name}": ${message}`);
      } finally {
        setActionState(null);
      }
    },
    [onRefresh]
  );

  const hasUploading = uploadingFiles.size > 0;

  if (loading) {
    return (
      <div className="surface-card editable-section">
        <div className="table-header">
          <div className="table-header-title-group">
            <h3 className="editable-section-title">Attachments</h3>
          </div>
        </div>
        <div className="muted-text section-empty-state-compact">Loading attachments...</div>
      </div>
    );
  }

  return (
    <div className="surface-card editable-section">
      <div className="table-header">
        <div className="table-header-title-group">
          <h3 className="editable-section-title">Attachments</h3>
          {attachments.length > 0 && (
            <span className="badge blue">{attachments.length}</span>
          )}
        </div>
        {canEdit && (
          <button
            className="topbar-button"
            type="button"
            onClick={() => fileInputRef.current?.click()}
            disabled={hasUploading}
          >
            Upload
          </button>
        )}
        <input
          ref={fileInputRef}
          type="file"
          multiple
          className="editable-file-input"
          onChange={handleFileSelect}
          disabled={hasUploading}
          style={{ display: "none" }}
        />
      </div>

      {error && (
        <div className="editable-error" style={{ margin: "8px 0 0" }}>
          {error}
          <button
            className="topbar-button ghost"
            type="button"
            onClick={() => setError(null)}
            style={{ marginLeft: 8, padding: "2px 8px", fontSize: 11 }}
          >
            Dismiss
          </button>
        </div>
      )}

      {attachments.length === 0 && !hasUploading ? (
        <div className="muted-text section-empty-state-compact">
          No attachments yet. Upload a file to get started.
        </div>
      ) : (
        <ul className="attachments-list">
          {attachments.map((attachment) => {
            const downloading = isActionInProgress(attachment.id, "download");
            const deleting = isActionInProgress(attachment.id, "delete");
            return (
              <li key={attachment.id} className="attachment-item">
                <span className="attachment-type-badge">{getFileTypeLabel(attachment.file_name)}</span>
                <span className="attachment-name" data-tooltip={buildTooltip(attachment)}>
                  {attachment.file_name}
                </span>
                <button
                  className="attachment-action-btn"
                  type="button"
                  onClick={() => handleDownload(attachment)}
                  disabled={downloading || deleting}
                  title="Download"
                >
                  {downloading ? "..." : "Download"}
                </button>
                {canEdit && (
                  <button
                    className="attachment-action-btn attachment-action-btn-danger"
                    type="button"
                    onClick={() => handleRemove(attachment)}
                    disabled={downloading || deleting}
                    title="Delete"
                  >
                    {deleting ? "..." : "Delete"}
                  </button>
                )}
              </li>
            );
          })}
          {Array.from(uploadingFiles).map((fileName) => (
            <li key={`uploading-${fileName}`} className="attachment-item attachment-item-uploading">
              <span className="attachment-type-badge">FILE</span>
              <span className="attachment-name" data-tooltip={fileName}>
                {fileName}
              </span>
              <span className="attachment-meta">Uploading...</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

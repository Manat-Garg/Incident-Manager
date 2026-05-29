import { useEffect, useCallback, useRef, useState, useMemo } from "react";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import { Attachment } from "../../../../types/attachment";
import { uploadAttachment, deleteAttachment, downloadAttachment } from "../../../../api/endpoints/attachments";
import EditableSectionShell from "../../../../components/shared/EditableSectionShell";

export type UploadState = "idle" | "uploading" | "uploaded" | "failed";

export type AttachmentRow = Attachment & {
  uploadState?: UploadState;
  uploadError?: string;
};

type AttachmentsSectionProps = {
  incidentId: string;
  attachments: Attachment[];
  onAttachmentsChange: (attachments: Attachment[]) => void;
};

function getFileIcon(filename: string): string {
  const ext = filename.split(".").pop()?.toLowerCase() ?? "";
  if (["pdf"].includes(ext)) return "📄";
  if (["png", "jpg", "jpeg", "gif", "svg", "webp"].includes(ext)) return "🖼️";
  if (["csv"].includes(ext)) return "📊";
  if (["json", "xml", "yaml", "yml"].includes(ext)) return "📋";
  if (["txt", "log", "md"].includes(ext)) return "📝";
  return "📎";
}

export default function AttachmentsSection({
  incidentId,
  attachments,
  onAttachmentsChange,
}: AttachmentsSectionProps) {
  const canEdit = useCan(INCIDENT_UPDATE);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [items, setItems] = useState<AttachmentRow[]>(attachments);
  const [fileError, setFileError] = useState<string | null>(null);

  useEffect(() => {
    if (!isEditing) {
      setItems(attachments);
    }
  }, [attachments, isEditing]);

  const hasChanges = useMemo(() => {
    if (items.length !== attachments.length) return true;
    return items.some((item, i) => item.id !== attachments[i]?.id);
  }, [items, attachments]);

  const enterEditMode = useCallback(() => {
    setItems(attachments);
    setIsEditing(true);
    setFileError(null);
  }, [attachments]);

  const handleDownload = useCallback(async (attachment: Attachment) => {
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
      // Error handled by caller
    }
  }, []);

  const handleUpload = useCallback(
    async (file: File) => {
      const tempId = `pending-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
      const pendingItem: AttachmentRow = {
        id: tempId,
        file_name: file.name,
        size: file.size,
        content_type: file.type || "application/octet-stream",
        uploaded_at: new Date().toISOString(),
        uploadState: "uploading",
      };
      setItems((prev) => [...prev, pendingItem]);

      try {
        const uploaded = await uploadAttachment(incidentId, file);
        setItems((prev) =>
          prev.map((item) =>
            item.id === tempId
              ? { ...uploaded, uploadState: "uploaded" as UploadState }
              : item
          )
        );
      } catch (err) {
        const message = err instanceof Error ? err.message : "Upload failed";
        setItems((prev) =>
          prev.map((item) =>
            item.id === tempId
              ? { ...item, uploadState: "failed" as UploadState, uploadError: message }
              : item
          )
        );
        setFileError(message);
      }
    },
    [incidentId]
  );

  const handleFileSelect = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setFileError(null);
      const files = e.target.files;
      if (!files || files.length === 0) return;
      Array.from(files).forEach((file) => handleUpload(file));
      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }
    },
    [handleUpload]
  );

  const handleRemove = useCallback(
    async (index: number) => {
      const item = items[index];
      if (!item) return;

      if (item.uploadState === "uploading") {
        // Cannot remove while uploading; just hide from UI for now
        setItems((prev) => prev.filter((_, i) => i !== index));
        return;
      }

      if (item.uploadState === "failed" || item.id.startsWith("pending-")) {
        setItems((prev) => prev.filter((_, i) => i !== index));
        return;
      }

      try {
        await deleteAttachment(item.id);
        setItems((prev) => prev.filter((_, i) => i !== index));
      } catch (err) {
        const message = err instanceof Error ? err.message : "Delete failed";
        setFileError(message);
      }
    },
    [items]
  );

  const handleSave = useCallback(async () => {
    const uploadingCount = items.filter((i) => i.uploadState === "uploading").length;
    if (uploadingCount > 0) {
      setFileError(`Wait for ${uploadingCount} upload(s) to complete before saving.`);
      return;
    }

    const failedCount = items.filter((i) => i.uploadState === "failed").length;
    if (failedCount > 0) {
      setFileError(`Remove ${failedCount} failed upload(s) before saving.`);
      return;
    }

    setIsSaving(true);
    try {
      const cleanAttachments = items
        .filter((i) => !i.id.startsWith("pending-"))
        .map(({ uploadState, uploadError, ...rest }) => rest);
      await onAttachmentsChange(cleanAttachments);
      setIsEditing(false);
      setFileError(null);
    } catch (err) {
      const message = err instanceof Error ? err.message : "Save failed";
      setFileError(message);
    } finally {
      setIsSaving(false);
    }
  }, [items, onAttachmentsChange]);

  const handleCancel = useCallback(() => {
    // Remove any pending/failed uploads that were created during this edit session
    const uploadedOnly = items.filter(
      (i) => !i.id.startsWith("pending-")
    );
    // If we removed items that were already on the server, we don't auto-delete them
    // The user must explicitly remove them.
    setItems(uploadedOnly.length === attachments.length ? attachments : uploadedOnly);
    setIsEditing(false);
    setFileError(null);
  }, [items, attachments]);

  return (
    <EditableSectionShell
      title="Files"
      count={attachments.length}
      isEditing={isEditing}
      isSaving={isSaving}
      hasChanges={hasChanges}
      onEdit={canEdit ? enterEditMode : undefined}
      onSave={handleSave}
      onCancel={handleCancel}
    >
      {attachments.length === 0 && !isEditing ? (
        <div className="muted-text section-empty-state-compact">
          No files attached.
        </div>
      ) : (
        <ul className="attachments-list">
          {(isEditing ? items : attachments).map((item, index) => {
            const icon = getFileIcon(item.file_name);
            const row = isEditing ? items[index] : null;
            const isUploading = row?.uploadState === "uploading";
            const isFailed = row?.uploadState === "failed";
            return (
              <li key={item.id} className="attachment-item">
                <span className="attachment-icon">{icon}</span>
                <span className="attachment-name" title={item.file_name}>
                  {item.file_name}
                  {isUploading && (
                    <span className="attachment-pending"> (uploading…)</span>
                  )}
                  {isFailed && (
                    <span className="attachment-pending" style={{ color: "var(--danger)" }}>
                      {" "}(failed{row?.uploadError ? `: ${row.uploadError}` : ""})
                    </span>
                  )}
                </span>
                {isEditing ? (
                  <button
                    className="attachment-download"
                    type="button"
                    onClick={() => handleRemove(index)}
                    disabled={isSaving || isUploading}
                  >
                    {isUploading ? "…" : "Remove"}
                  </button>
                ) : (
                  <button
                    className="attachment-download"
                    type="button"
                    onClick={() => handleDownload(item)}
                  >
                    Download
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      )}

      {isEditing && (
        <div className="editable-add-form">
          <div className="editable-add-actions">
            <button
              className="topbar-button"
              type="button"
              onClick={() => fileInputRef.current?.click()}
              disabled={isSaving}
            >
              📎 Upload File
            </button>
            <input
              ref={fileInputRef}
              type="file"
              multiple
              className="editable-file-input"
              onChange={handleFileSelect}
              disabled={isSaving}
            />
          </div>

          {fileError ? <div className="editable-error">{fileError}</div> : null}
        </div>
      )}
    </EditableSectionShell>
  );
}

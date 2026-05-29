import { ReactNode } from "react";

type EditableSectionShellProps = {
  title: string;
  count: number;
  isEditing: boolean;
  isSaving: boolean;
  hasChanges: boolean;
  /** When omitted, the Edit button is hidden (useful for RBAC read-only views). */
  onEdit?: () => void;
  onSave: () => void;
  onCancel: () => void;
  children: ReactNode;
};

export default function EditableSectionShell({
  title,
  count,
  isEditing,
  isSaving,
  hasChanges,
  onEdit,
  onSave,
  onCancel,
  children,
}: EditableSectionShellProps) {
  return (
    <div className="surface-card editable-section">
      <div className="table-header">
        <div className="table-header-title-group">
          <h3>{title}</h3>
          <span className="badge blue">{count}</span>
        </div>
        {isEditing ? (
          <div className="editable-section-actions">
            <button
              className="topbar-button primary"
              type="button"
              onClick={onSave}
              disabled={isSaving || !hasChanges}
            >
              {isSaving ? "Saving..." : "Save"}
            </button>
            <button
              className="topbar-button ghost"
              type="button"
              onClick={onCancel}
              disabled={isSaving}
            >
              Cancel
            </button>
          </div>
        ) : onEdit ? (
          <button className="topbar-button" type="button" onClick={onEdit}>
            Edit
          </button>
        ) : null}
      </div>
      {children}
    </div>
  );
}

import { ReactNode } from "react";

type EditableSectionShellProps = {
  title: string;
  /** When omitted, no count badge is rendered next to the title. */
  count?: number;
  isEditing: boolean;
  isSaving: boolean;
  hasChanges: boolean;
  /** When omitted, the Edit button is hidden (useful for RBAC read-only views). */
  onEdit?: () => void;
  /** When provided, renders an "Add" button instead of "Edit". Calls onEdit internally. */
  onAdd?: () => void;
  /** Custom label for the primary action button (defaults to "Edit"). */
  actionLabel?: string;
  onSave: () => void;
  onCancel: () => void;
  children: ReactNode;
  className?: string;
};

export default function EditableSectionShell({
  title,
  count,
  isEditing,
  isSaving,
  hasChanges,
  onEdit,
  onAdd,
  actionLabel,
  onSave,
  onCancel,
  children,
  className,
}: EditableSectionShellProps) {
  const primaryAction = onAdd ?? onEdit;
  const label = actionLabel ?? (onAdd ? "Add" : "Edit");

  return (
    <div className={`surface-card editable-section${className ? ` ${className}` : ""}`}>
      <div className="table-header">
        <div className="table-header-title-group">
          <h3>{title}</h3>
          {count !== undefined && <span className="badge blue">{count}</span>}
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
        ) : primaryAction ? (
          <button className="topbar-button" type="button" onClick={primaryAction}>
            {label}
          </button>
        ) : null}
      </div>
      {children}
    </div>
  );
}

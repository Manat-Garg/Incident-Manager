import { ChangeEvent } from "react";
import { useEditableField } from "./useEditableField";

type EditableTextareaProps = {
  value: string;
  onSave: (value: string) => Promise<void>;
  label?: string;
  placeholder?: string;
  rows?: number;
  className?: string;
};

export default function EditableTextarea({
  value,
  onSave,
  label,
  placeholder,
  rows = 3,
  className = "",
}: EditableTextareaProps) {
  const { isEditing, isSaving, error, draftValue, enterEdit, handleSave, handleCancel, setDraftValue } =
    useEditableField(value, onSave);

  if (isEditing) {
    return (
      <div className={`editable-field ${className}`}>
        {label ? <span className="editable-label">{label}</span> : null}
        <textarea
          className="search-input editable-textarea"
          value={draftValue}
          placeholder={placeholder}
          rows={rows}
          onChange={(e: ChangeEvent<HTMLTextAreaElement>) => setDraftValue(e.target.value)}
          disabled={isSaving}
          autoFocus
        />
        <div className="editable-input-row editable-input-row-margin">
          <button className="topbar-button" type="button" onClick={handleSave} disabled={isSaving}>
            {isSaving ? "..." : "Save"}
          </button>
          <button className="topbar-button ghost" type="button" onClick={handleCancel} disabled={isSaving}>
            Cancel
          </button>
        </div>
        {error ? <div className="editable-error">{error}</div> : null}
      </div>
    );
  }

  return (
    <div className={`editable-field ${className}`} onClick={enterEdit} role="button" tabIndex={0} title="Click to edit">
      {label ? <span className="editable-label">{label}</span> : null}
      <span className="editable-value">{value || placeholder || "—"}</span>
    </div>
  );
}

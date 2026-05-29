import { ChangeEvent } from "react";
import { useEditableField } from "./useEditableField";

type EditableTextFieldProps = {
  value: string;
  onSave: (value: string) => Promise<void>;
  label?: string;
  placeholder?: string;
  className?: string;
};

export default function EditableTextField({
  value,
  onSave,
  label,
  placeholder,
  className = "",
}: EditableTextFieldProps) {
  const { isEditing, isSaving, error, draftValue, enterEdit, handleSave, handleCancel, setDraftValue } =
    useEditableField(value, onSave);

  if (isEditing) {
    return (
      <div className={`editable-field ${className}`}>
        {label ? <span className="editable-label">{label}</span> : null}
        <div className="editable-input-row">
          <input
            className="search-input editable-input"
            type="text"
            value={draftValue}
            placeholder={placeholder}
            onChange={(e: ChangeEvent<HTMLInputElement>) => setDraftValue(e.target.value)}
            disabled={isSaving}
            autoFocus
          />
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

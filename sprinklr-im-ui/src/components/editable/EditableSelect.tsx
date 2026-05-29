import { ChangeEvent } from "react";
import { useEditableField } from "./useEditableField";

type SelectOption = { label: string; value: string };

type EditableSelectProps = {
  value: string;
  options: SelectOption[];
  onSave: (value: string) => Promise<void>;
  label?: string;
  className?: string;
};

export default function EditableSelect({
  value,
  options,
  onSave,
  label,
  className = "",
}: EditableSelectProps) {
  const { isEditing, isSaving, error, draftValue, enterEdit, handleSave, handleCancel, setDraftValue } =
    useEditableField(value, onSave);

  const currentLabel = options.find((o) => o.value === value)?.label ?? value;

  if (isEditing) {
    return (
      <div className={`editable-field ${className}`}>
        {label ? <span className="editable-label">{label}</span> : null}
        <div className="editable-input-row">
          <select
            className="filter-select editable-select"
            value={draftValue}
            onChange={(e: ChangeEvent<HTMLSelectElement>) => setDraftValue(e.target.value)}
            disabled={isSaving}
            autoFocus
          >
            {options.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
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
      <span className="editable-value">{currentLabel}</span>
    </div>
  );
}

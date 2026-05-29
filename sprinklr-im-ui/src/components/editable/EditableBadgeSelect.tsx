import { ChangeEvent } from "react";
import { useEditableField } from "./useEditableField";

type BadgeOption = {
  label: string;
  value: string;
  tone: "red" | "orange" | "green" | "blue" | "purple";
};

type EditableBadgeSelectProps = {
  value: string;
  options: BadgeOption[];
  onSave: (value: string) => Promise<void>;
  className?: string;
};

export default function EditableBadgeSelect({
  value,
  options,
  onSave,
  className = "",
}: EditableBadgeSelectProps) {
  const { isEditing, isSaving, error, draftValue, enterEdit, handleSave, handleCancel, setDraftValue } =
    useEditableField(value, onSave);

  const currentOption = options.find((o) => o.value === value);
  const badgeClass = currentOption ? `badge ${currentOption.tone}` : "badge blue";

  if (isEditing) {
    return (
      <div className={`editable-field ${className}`}>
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
    <span className={`editable-badge-wrapper ${className}`} onClick={enterEdit} role="button" tabIndex={0} title="Click to edit">
      <span className={badgeClass}>{currentOption?.label ?? value}</span>
    </span>
  );
}

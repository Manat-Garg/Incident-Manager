import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";
import DirectoryGroupMultiSelect from "./DirectoryGroupMultiSelect";
import PeoplePickerWrapper from "./PeoplePickerWrapper";

type CreateBridgeModalProps = {
  incidentId: string;
  onSubmit: (
    name: string,
    groupIds: string[],
    individuals: PeoplePickerUser[]
  ) => Promise<void>;
  onCancel: () => void;
  loading?: boolean;
};

export default function CreateBridgeModal({
  onSubmit,
  onCancel,
  loading = false,
}: CreateBridgeModalProps) {
  const [name, setName] = useState("");
  const [selectedGroupIds, setSelectedGroupIds] = useState<string[]>([]);
  const [selectedIndividuals, setSelectedIndividuals] = useState<PeoplePickerUser[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    function handleEscape(e: KeyboardEvent) {
      if (e.key === "Escape") onCancel();
    }
    document.addEventListener("keydown", handleEscape);
    return () => document.removeEventListener("keydown", handleEscape);
  }, [onCancel]);

  const handleSubmit = async () => {
    if (!name.trim()) {
      setError("Bridge name is required.");
      return;
    }
    setError(null);
    await onSubmit(name.trim(), selectedGroupIds, selectedIndividuals);
  };

  const dialog = (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      onClick={(e) => {
        if (e.target === e.currentTarget) onCancel();
      }}
    >
      <div className="modal-card bridge-modal">
        <div className="modal-header">
          <h3 className="modal-title">Create Bridge</h3>
        </div>

        <div className="modal-section">
          <label className="bridge-modal-label">
            Bridge Name <span className="bridge-modal-required">*</span>
          </label>
          <input
            type="text"
            className="search-input"
            value={name}
            onChange={(e) => {
              setName(e.target.value);
              setError(null);
            }}
            placeholder="e.g. SEV1 Main Bridge"
            autoFocus
          />
        </div>

        <div className="modal-section">
          <label className="bridge-modal-label">Entra Groups</label>
          <DirectoryGroupMultiSelect
            selectedIds={selectedGroupIds}
            onChange={setSelectedGroupIds}
            placeholder="Search Entra groups..."
          />
        </div>

        <div className="modal-section">
          <label className="bridge-modal-label">Individuals</label>
          <PeoplePickerWrapper
            selected={selectedIndividuals}
            onChange={setSelectedIndividuals}
          />
        </div>

        {error && <div className="bridge-modal-error">{error}</div>}

        <div className="modal-actions">
          <button className="topbar-button" onClick={onCancel} disabled={loading}>
            Cancel
          </button>
          <button
            className="topbar-button primary"
            onClick={handleSubmit}
            disabled={loading || !name.trim()}
          >
            {loading ? "Creating..." : "Create Bridge"}
          </button>
        </div>
      </div>
    </div>
  );

  return typeof document !== "undefined" ? createPortal(dialog, document.body) : null;
}

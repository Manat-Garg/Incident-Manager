import { useState, useEffect, useCallback } from "react";
import { Incident } from "../../../../types/incident";
import { WorkflowConfig } from "../../../../types/workflow";
import { getAllowedTransitions, statusTone } from "../../utils/workflow";

type StatusTransitionModalProps = {
  incident: Incident | null;
  workflowConfig?: WorkflowConfig;
  onSubmit: (newState: string, description: string) => Promise<void>;
  onCancel: () => void;
};

export default function StatusTransitionModal({
  incident,
  workflowConfig,
  onSubmit,
  onCancel,
}: StatusTransitionModalProps) {
  const [selectedState, setSelectedState] = useState<string | null>(null);
  const [description, setDescription] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  const currentState = incident?.state ?? "open";
  const nextStatuses = getAllowedTransitions(currentState, workflowConfig);

  const canSubmit = Boolean(selectedState && description.trim().length > 0 && !isSubmitting);

  const handleSubmit = useCallback(async () => {
    if (!canSubmit || !incident || !selectedState) return;
    setIsSubmitting(true);
    try {
      await onSubmit(selectedState, description.trim());
    } finally {
      setIsSubmitting(false);
    }
  }, [canSubmit, incident, selectedState, description, onSubmit]);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        onCancel();
      }
      if (e.key === "Enter" && (e.metaKey || e.ctrlKey) && canSubmit) {
        e.preventDefault();
        handleSubmit();
      }
    };
    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [onCancel, canSubmit, handleSubmit]);

  if (!incident) return null;

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="status-transition-title"
      onClick={(e) => {
        if (e.target === e.currentTarget) onCancel();
      }}
    >
      <div className="modal-card status-transition-modal">
        <div className="modal-header">
          <div className="modal-title-group">
            <div>
              <h3 id="status-transition-title">Change Status</h3>
              <div className="muted-text">{incident.title}</div>
            </div>
          </div>
        </div>

        <div className="modal-section">
          <div className="status-transition-current">
            <span className="status-updater-label">Current Status</span>
            <span className={`badge ${statusTone(currentState, workflowConfig)}`}>
              {currentState.toUpperCase()}
            </span>
          </div>

          <div className="status-transition-options">
            <span className="status-updater-label">Select Next Status</span>
            {nextStatuses.length === 0 ? (
              <div className="muted-text section-empty-state-compact">
                No transitions available for this state.
              </div>
            ) : (
              <div className="status-transition-options-grid" role="radiogroup" aria-label="Next status options">
                {nextStatuses.map((status) => (
                  <button
                    key={status}
                    type="button"
                    role="radio"
                    aria-checked={selectedState === status}
                    className={`status-transition-option ${selectedState === status ? "selected" : ""} ${statusTone(status, workflowConfig)}`}
                    onClick={() => setSelectedState(status)}
                    disabled={isSubmitting}
                  >
                    {status.toUpperCase()}
                  </button>
                ))}
              </div>
            )}
          </div>

          <div className="status-transition-description">
            <label htmlFor="status-transition-description" className="status-updater-label">
              Description <span className="status-transition-required" aria-hidden="true">*</span>
            </label>
            <textarea
              id="status-transition-description"
              className="search-input"
              placeholder="Add a description about this status transition..."
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              disabled={isSubmitting}
              rows={4}
              aria-required="true"
            />
          </div>
        </div>

        <div className="modal-actions">
          <button className="topbar-button" type="button" onClick={onCancel} disabled={isSubmitting}>
            Cancel
          </button>
          <button
            className="topbar-button primary"
            type="button"
            onClick={handleSubmit}
            disabled={!canSubmit}
            aria-busy={isSubmitting}
          >
            {isSubmitting ? "Updating..." : "Confirm"}
          </button>
        </div>
      </div>
    </div>
  );
}

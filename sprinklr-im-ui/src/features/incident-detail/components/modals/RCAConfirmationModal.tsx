import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";

type RCAConfirmationModalProps = {
  incidentTitle?: string | null;
  isSubmitting: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

export default function RCAConfirmationModal({
  incidentTitle,
  isSubmitting,
  onConfirm,
  onCancel,
}: RCAConfirmationModalProps) {
  const confirmButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        onCancel();
      }
    };
    document.addEventListener("keydown", handleKeyDown);
    confirmButtonRef.current?.focus();
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [onCancel]);

  const dialog = (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="rca-confirmation-title"
      onClick={(e) => {
        if (e.target === e.currentTarget) onCancel();
      }}
    >
      <div className="modal-card rca-confirmation-modal">
        <div className="modal-header">
          <h3 id="rca-confirmation-title">Approve RCA?</h3>
        </div>

        <div className="modal-section">
          <p className="modal-copy">
            {incidentTitle ? <strong>{incidentTitle}</strong> : "This RCA"} will be marked as approved.
            Approved RCA details may be shared with connected systems and stakeholders.
          </p>
        </div>

        <div className="modal-actions">
          <button className="topbar-button" type="button" onClick={onCancel} disabled={isSubmitting}>
            Cancel
          </button>
          <button
            ref={confirmButtonRef}
            className="topbar-button primary"
            type="button"
            onClick={onConfirm}
            disabled={isSubmitting}
            aria-busy={isSubmitting}
          >
            {isSubmitting ? "Approving..." : "Approve RCA"}
          </button>
        </div>
      </div>
    </div>
  );

  return typeof document !== "undefined" ? createPortal(dialog, document.body) : null;
}

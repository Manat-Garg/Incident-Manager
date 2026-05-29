import { useEffect, useCallback } from "react";
import IncidentCreateForm from "./IncidentCreateForm";
import { useCreateIncident } from "../hooks/useCreateIncident";
import { useFormOptions } from "../../incident-form/hooks/useFormOptions";
import { QuickIncidentFormData } from "../types";
import "./QuickIncidentModal.css";

type QuickIncidentModalProps = {
  isOpen: boolean;
  onClose: () => void;
};

export default function QuickIncidentModal({ isOpen, onClose }: QuickIncidentModalProps) {
  const { status, error, submit, reset, validate } = useCreateIncident();
  const { serviceOptions, teamOptions } = useFormOptions();

  useEffect(() => {
    if (!isOpen) {
      reset();
    }
  }, [isOpen, reset]);

  useEffect(() => {
    function handleEscape(event: KeyboardEvent) {
      if (event.key === "Escape" && isOpen && status !== "loading") {
        onClose();
      }
    }
    document.addEventListener("keydown", handleEscape);
    return () => document.removeEventListener("keydown", handleEscape);
  }, [isOpen, onClose, status]);

  const handleSubmit = useCallback(
    async (form: QuickIncidentFormData) => {
      const success = await submit(form);
      if (success) {
        onClose();
      }
    },
    [submit, onClose]
  );

  if (!isOpen) return null;

  return (
    <div
      className="qic-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label="Quick incident creation"
      onClick={(e) => {
        if (e.target === e.currentTarget && status !== "loading") {
          onClose();
        }
      }}
    >
      <div className="qic-modal">
        <div className="qic-header">
          <div>
            <h2 className="qic-title">Declare Incident</h2>
            <p className="qic-subtitle">Create an incident in seconds. Enrich details later.</p>
          </div>
          {status !== "loading" ? (
            <button
              type="button"
              className="qic-close"
              onClick={onClose}
              aria-label="Close modal"
            >
              ×
            </button>
          ) : null}
        </div>

        <IncidentCreateForm
          onSubmit={handleSubmit}
          validate={validate}
          serviceOptions={serviceOptions}
          teamOptions={teamOptions}
          status={status}
          error={error}
        />
      </div>
    </div>
  );
}

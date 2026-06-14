import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import type { Bridge, ParticipantResult, MeetingParticipant } from "../../../../types/bridge";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";
import { getBridgeParticipants } from "../../../../api/endpoints/bridges";
import DirectoryGroupMultiSelect from "./DirectoryGroupMultiSelect";
import PeoplePickerWrapper from "./PeoplePickerWrapper";

type ManageParticipantsModalProps = {
  bridge: Bridge;
  onSubmit: (
    bridgeId: string,
    groupIds: string[],
    individuals: PeoplePickerUser[]
  ) => Promise<ParticipantResult | null>;
  onCancel: () => void;
  loading?: boolean;
};

export default function ManageParticipantsModal({
  bridge,
  onSubmit,
  onCancel,
  loading = false,
}: ManageParticipantsModalProps) {
  const [selectedGroupIds, setSelectedGroupIds] = useState<string[]>([]);
  const [selectedIndividuals, setSelectedIndividuals] = useState<PeoplePickerUser[]>([]);
  const [result, setResult] = useState<ParticipantResult | null>(null);
  const [currentParticipants, setCurrentParticipants] = useState<MeetingParticipant[]>([]);
  const [participantsLoading, setParticipantsLoading] = useState(true);
  const [participantsError, setParticipantsError] = useState<string | null>(null);

  useEffect(() => {
    async function fetchParticipants() {
      try {
        setParticipantsLoading(true);
        setParticipantsError(null);
        const res = await getBridgeParticipants(bridge.incidentId, bridge.id);
        setCurrentParticipants(res.participants);
      } catch (err) {
        setParticipantsError("Failed to load participants");
      } finally {
        setParticipantsLoading(false);
      }
    }
    fetchParticipants();
  }, [bridge.id]);

  useEffect(() => {
    function handleEscape(e: KeyboardEvent) {
      if (e.key === "Escape" && !loading) onCancel();
    }
    document.addEventListener("keydown", handleEscape);
    return () => document.removeEventListener("keydown", handleEscape);
  }, [onCancel, loading]);

  const handleSubmit = async () => {
    const res = await onSubmit(
      bridge.id,
      selectedGroupIds,
      selectedIndividuals,
    );
    setResult(res ?? null);
  };

  const dialog = (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      onClick={(e) => {
        if (e.target === e.currentTarget && !loading) onCancel();
      }}
    >
      <div className="modal-card bridge-modal bridge-modal-large">
        <div className="modal-header">
          <h3 className="modal-title">Manage Participants</h3>
        </div>

        <div className="bridge-modal-bridge-info">
          <span className="bridge-modal-bridge-name">{bridge.title}</span>
        </div>

        <div className="modal-section">
          <label className="bridge-modal-label">Add Entra Groups</label>
          <DirectoryGroupMultiSelect
            selectedIds={selectedGroupIds}
            onChange={setSelectedGroupIds}
            placeholder="Search Entra groups..."
          />
        </div>

        <div className="modal-section">
          <label className="bridge-modal-label">Add Individuals</label>
          <PeoplePickerWrapper
            selected={selectedIndividuals}
            onChange={setSelectedIndividuals}
          />
        </div>

        {result && (
          <div className="bridge-modal-result">
            {result.added.length > 0 && (
              <div className="bridge-modal-result-added">
                <strong>{result.added.length}</strong> participant{result.added.length !== 1 ? "s" : ""} added
              </div>
            )}
            {result.skipped.length > 0 && (
              <div className="bridge-modal-result-skipped">
                <strong>{result.skipped.length}</strong> user{result.skipped.length !== 1 ? "s" : ""} already existed and were skipped
              </div>
            )}
            {result.failed.length > 0 && (
              <div className="bridge-modal-result-failed">
                <strong>{result.failed.length}</strong> failed:{" "}
                {result.failed.map((f) => f.email).join(", ")}
              </div>
            )}
          </div>
        )}

        <div className="modal-section">
          <label className="bridge-modal-label">Current Participants</label>
          <div className="bridge-modal-participants-list">
            {participantsLoading ? (
              <span className="muted-text">Loading participants...</span>
            ) : participantsError ? (
              <span className="muted-text">{participantsError}</span>
            ) : currentParticipants.length === 0 ? (
              <span className="muted-text">No participants currently found.</span>
            ) : (
              currentParticipants.map((p, idx) => (
                <div key={p.id || p.email || idx} className="bridge-modal-participant-item">
                  <span className="bridge-modal-participant-email">{p.email}</span>
                </div>
              ))
            )}
          </div>
        </div>

        <div className="modal-actions">
          <button
            className="topbar-button"
            onClick={onCancel}
            disabled={loading}
          >
            {result ? "Close" : "Cancel"}
          </button>
          {!result && (
            <button
              className="topbar-button primary"
              onClick={handleSubmit}
              disabled={
                loading ||
                (selectedGroupIds.length === 0 &&
                  selectedIndividuals.length === 0)
              }
            >
              {loading ? "Adding..." : "Add Participants"}
            </button>
          )}
        </div>
      </div>
    </div>
  );

  return typeof document !== "undefined" ? createPortal(dialog, document.body) : null;
}

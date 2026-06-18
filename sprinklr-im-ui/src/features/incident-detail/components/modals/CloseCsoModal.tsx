import { Incident } from "../../../../types/incident";
import type { Stakeholder } from "../../../../api/endpoints/stakeholders";

type CloseCsoModalProps = {
  activeIncidentId: string;
  incident: Incident | null;
  /** Real assigned owners (stakeholders) for this incident. */
  owners?: Stakeholder[];
  onCancel: () => void;
  onConfirm: () => void;
};

const AVATAR_TONES = ["blue", "purple", "green", "orange", "red"];

function initials(name: string, email: string): string {
  const source = (name || email || "?").trim();
  const parts = source.split(/\s+/).filter(Boolean);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return source.slice(0, 2).toUpperCase();
}

export default function CloseCsoModal({ activeIncidentId, incident, owners, onCancel, onConfirm }: CloseCsoModalProps) {
  const ownerList = owners ?? [];
  const ownerCount = ownerList.length;

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true">
      <div className="modal-card">
        <div className="modal-header">
          <div className="modal-title-group">
            <div className="modal-icon">OK</div>
            <div>
              <h3>Close CSO - {activeIncidentId}</h3>
              <div className="muted-text">"{incident?.title ?? "Untitled Incident"}"</div>
            </div>
          </div>
        </div>
        <div className="modal-section">
          <div className="modal-kicker">
            {ownerCount === 0
              ? "NO OWNERS ASSIGNED"
              : `RCA WILL BE SHARED WITH ${ownerCount} ${ownerCount === 1 ? "OWNER" : "OWNERS"}`}
          </div>
          {ownerCount === 0 ? (
            <div className="muted-text">
              No owners have been assigned to this incident yet.
            </div>
          ) : (
            <div className="modal-list">
              {ownerList.map((owner, index) => (
                <div className="modal-row" key={owner.id}>
                  <div className={`modal-avatar ${AVATAR_TONES[index % AVATAR_TONES.length]}`}>
                    {initials(owner.displayName, owner.email)}
                  </div>
                  <div className="modal-row-text">
                    <strong>{owner.displayName || owner.email}</strong>
                    <span className="muted-text">{owner.email}</span>
                  </div>
                  <button className="modal-row-action" type="button">Notify</button>
                </div>
              ))}
            </div>
          )}
          <div className="modal-link-card">
            <div className="modal-link-title">RCA Team Link (shared with all owners)</div>
            <div className="modal-link-url">
              https://rca.sprinklr.com/incidents/{activeIncidentId}/rca
            </div>
            <div className="muted-text">
              Owners will receive an email with this link to review and collaborate on the RCA draft.
            </div>
          </div>
        </div>
        <div className="modal-actions">
          <button className="topbar-button" type="button" onClick={onCancel}>
            Cancel
          </button>
          <button className="topbar-button primary" type="button" onClick={onConfirm}>
            Confirm Close & Notify
          </button>
        </div>
      </div>
    </div>
  );
}

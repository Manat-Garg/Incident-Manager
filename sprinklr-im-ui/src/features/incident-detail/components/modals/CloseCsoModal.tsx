import { Incident } from "../../../../types/incident";

type CloseCsoModalProps = {
  activeIncidentId: string;
  incident: Incident | null;
  onCancel: () => void;
  onConfirm: () => void;
};

export default function CloseCsoModal({ activeIncidentId, incident, onCancel, onConfirm }: CloseCsoModalProps) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true">
      <div className="modal-card">
        <div className="modal-header">
          <div className="modal-title-group">
            <div className="modal-icon">OK</div>
            <div>
              <h3>Close CSO - {activeIncidentId}</h3>
              <div className="muted-text">"{incident?.title ?? "Archive Job Failure"}"</div>
            </div>
          </div>
        </div>
        <div className="modal-section">
          <div className="modal-kicker">RCA WILL BE SHARED WITH 3 STAKEHOLDERS</div>
          <div className="modal-list">
            <div className="modal-row">
              <div className="modal-avatar blue">GP</div>
              <div className="modal-row-text">
                <strong>G. Patel</strong>
                <span className="muted-text">IM</span>
              </div>
              <button className="modal-row-action" type="button">Notify</button>
            </div>
            <div className="modal-row">
              <div className="modal-avatar purple">PL</div>
              <div className="modal-row-text">
                <strong>P. Li</strong>
                <span className="muted-text">Tech Lead</span>
              </div>
              <button className="modal-row-action" type="button">Notify</button>
            </div>
            <div className="modal-row">
              <div className="modal-avatar green">JT</div>
              <div className="modal-row-text">
                <strong>J. Taylor</strong>
                <span className="muted-text">Comms Lead</span>
              </div>
              <button className="modal-row-action" type="button">Notify</button>
            </div>
          </div>
          <div className="modal-link-card">
            <div className="modal-link-title">RCA Team Link (shared with all stakeholders)</div>
            <div className="modal-link-url">
              https://rca.sprinklr.com/incidents/{activeIncidentId}/rca
            </div>
            <div className="muted-text">
              Stakeholders will receive an email with this link to review and collaborate on the RCA draft.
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

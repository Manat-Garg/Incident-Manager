import { useEffect, useMemo, useState } from "react";
import {
  addParticipants,
  addTimelineEntry,
  getIncidentById,
  getIncidents,
  getRCA,
  getTimeline,
  getTimings,
  listParticipants,
  recordTiming,
  updateIncident,
  updateOrApproveRCA,
} from "../../services/incidents";
import { mockIncidents } from "../../mocks/incidents.mock";
import { Incident, IncidentDetailApi } from "../../types/incident";
import { Participant } from "../../types/participant";
import { TimelineEntry, Timing } from "../../types/timeline";

export function mapIncidentDetailApiToIncident(
  api: IncidentDetailApi
): Incident {
  return {
    id: api.id,
    title: api.title,

    description: api.description,

    severity: api.severity,

    state: api.current_state || "open",

    rca_approved: api.rca_approved ?? false,

    created_at: api.created_at,

    updated_at: api.updated_at,

    bridgeUrl:
      api.metadata?.bridge?.name || "",

    attachments: [
      ...(api.metadata?.important_urls || []),

      ...(api.metadata?.extended_details?.attachments?.map(
        (attachment) => attachment.url
      ) || []),
    ],

    jiraUrl:
      api.tickets?.[0]?.external_url || "",

    participants: [],
  };
}

const metricToneMap: Record<string, string> = {
  MTTD: "blue",
  MTTA: "purple",
  MTTM: "orange",
  MTTR: "green",
};

function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) {
    return "-";
  }

  const seconds = Math.round(ms / 1000);
  const minutes = Math.floor(seconds / 60);
  const remainingSeconds = seconds % 60;
  if (minutes > 0) {
    return `${minutes}m ${remainingSeconds}s`;
  }
  return `${remainingSeconds}s`;
}

function metricValueFromTimings(incident: Incident | null, timings: Timing[], key: string): string {
  if (!incident) {
    return "-";
  }
  const timing = timings.find((item) => item.key.toLowerCase() === key.toLowerCase());
  if (!timing) {
    return "-";
  }

  const start = new Date(incident.created_at).getTime();
  const end = new Date(timing.recorded_at).getTime();
  return formatDuration(end - start);
}

function severityBadgeTone(severity: string): "red" | "orange" | "green" {
  const normalized = severity.toUpperCase();

  if (normalized === "SEV0" || normalized === "SEV1") {
    return "red";
  }

  if (normalized === "SEV2") {
    return "orange";
  }

  return "green";
}

function addMinutes(base: string, minutes: number): string {
  return new Date(new Date(base).getTime() + minutes * 60 * 1000).toISOString();
}

function buildMockParticipants(incident: Incident): Participant[] {
  if (!incident.participants?.length) {
    return [];
  }
  return incident.participants.map((participant, index) => ({
    participant_id: participant.participant_id,
    role: index === 0 ? "Incident Commander" : participant.name,
    joined_at: incident.created_at,
  }));
}

function buildMockTimeline(incident: Incident): TimelineEntry[] {
  const base = incident.created_at;
  return [
    {
      id: `${incident.id}-timeline-1`,
      content: "Incident created and bridge initiated.",
      entry_type: "update",
      author_id: incident.participants?.[0]?.participant_id ?? "im-ui",
      created_at: base,
    }
  ];
}

function buildMockTimings(incident: Incident): Timing[] {
  const base = incident.created_at;
  return [
    { key: "mttd", label: "MTTD", recorded_at: "" },
    { key: "mtta", label: "MTTA", recorded_at: "" },
    { key: "mttm", label: "MTTM", recorded_at: "" },
    { key: "mttr", label: "MTTR", recorded_at: "" },
  ];
}

function buildMockState(incident: Incident) {
  return {
    incident,
    participants: buildMockParticipants(incident),
    timelineEntries: buildMockTimeline(incident),
    timings: buildMockTimings(incident),
    isRcaApproved: incident.rca_approved,
  };
}

type IncidentDetailProps = {
  incidentId?: string;
  onOpenRca?: (incidentId?: string) => void;
};

export default function IncidentDetail({ incidentId, onOpenRca }: IncidentDetailProps) {
  const [incident, setIncident] = useState<Incident | null>(null);
  const [participants, setParticipants] = useState<Participant[]>([]);
  const [timelineEntries, setTimelineEntries] = useState<TimelineEntry[]>([]);
  const [timings, setTimings] = useState<Timing[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<string | null>(null);
  const [participantName, setParticipantName] = useState("");
  const [timelineText, setTimelineText] = useState("");
  const [isRcaApproved, setIsRcaApproved] = useState<boolean | null>(null);
  const [showCloseCsoModal, setShowCloseCsoModal] = useState(false);

  const activeIncidentId = incident?.id ?? incidentId ?? "INC-077";

  const metricCards = useMemo(
    () => [
      { label: "MTTD", value: metricValueFromTimings(incident, timings, "mttd"), tone: "blue" },
      { label: "MTTA", value: metricValueFromTimings(incident, timings, "mtta"), tone: "purple" },
      { label: "MTTM", value: metricValueFromTimings(incident, timings, "mttm"), tone: "orange" },
      { label: "MTTR", value: metricValueFromTimings(incident, timings, "mttr"), tone: "green" },
    ],
    [incident, timings]
  );

  useEffect(() => {
    async function fetchIncidentData() {
      setLoading(true);
      setMessage(null);

      const mockIncident = incidentId
        ? mockIncidents.find(
          (item, index) =>
            `INC-${String(index + 1).padStart(3, "0")}` === incidentId
        ) ?? mockIncidents[0] ?? null
        : mockIncidents[0] ?? null;

      if (mockIncident) {
        const mockState = buildMockState(mockIncident);

        setIncident(mockState.incident);
        setParticipants(mockState.participants);
        setTimelineEntries(mockState.timelineEntries);
        setTimings(mockState.timings);
        setIsRcaApproved(mockState.isRcaApproved);
      }

      try {
        if (!incidentId) {
          return;
        }

        const incidentData = await getIncidentById(incidentId);
        setIncident(
          mapIncidentDetailApiToIncident(
            incidentData as IncidentDetailApi
          )
        );
      } catch {
        setMessage("Showing mock incident data until IM-core sync succeeds.");
      } finally {
        setLoading(false);
      }
    }

    fetchIncidentData();
  }, []);

  async function handleRecordTiming(key: string) {
    if (!incident) {
      return;
    }
    try {
      await recordTiming(incident.id, {
        key,
        recorded_at: new Date().toISOString(),
        note: "Recorded from incident detail UI",
      });
      const nextTimings = await getTimings(incident.id);
      setTimings(nextTimings);
      setMessage(`Recorded ${key.toUpperCase()} timing.`);
    } catch {
      setMessage("Failed to record timing.");
    }
  }

  async function handleAddParticipant() {
    if (!incident || !participantName.trim()) {
      return;
    }

    const id = participantName
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "_")
      .replace(/(^_|_$)/g, "");
    try {
      await addParticipants(incident.id, {
        participants: [{ participant_id: id || `user_${Date.now()}`, name: participantName.trim() }],
      });
      const nextParticipants = await listParticipants(incident.id);
      setParticipants(nextParticipants);
      setParticipantName("");
      setMessage("Participant added.");
    } catch {
      setMessage("Failed to add participant.");
    }
  }

  function handleOpenRca() {
    if (onOpenRca) {
      onOpenRca(activeIncidentId);
    }
  }

  function handleCloseCsoConfirm() {
    setShowCloseCsoModal(false);
    setMessage("CSO closed and stakeholders notified.");
  }

  async function handleAddTimelineEntry() {
    if (!incident || !timelineText.trim()) {
      return;
    }

    try {
      await addTimelineEntry(incident.id, {
        content: timelineText.trim(),
        entry_type: "update",
        timestamp: new Date().toISOString(),
        metadata: {},
      });
      const nextTimeline = await getTimeline(incident.id);
      setTimelineEntries(nextTimeline);
      setTimelineText("");
      setMessage("Timeline updated.");
    } catch {
      setMessage("Failed to add timeline entry.");
    }
  }

  async function handleApproveRCA() {
    if (!incident) {
      return;
    }

    try {
      const updatedRca = await updateOrApproveRCA(incident.id, { approved: true });
      setIsRcaApproved(Boolean(updatedRca.approved_at));
      setMessage("RCA approved.");
    } catch {
      setMessage("Failed to approve RCA.");
    }
  }

  async function handleEscalate() {
    if (!incident) {
      return;
    }
    try {
      const updated = await updateIncident(incident.id, {});
      setIncident(updated);
      setMessage("Incident escalated to P1.");
    } catch {
      setMessage("Failed to escalate incident.");
    }
  }

  return (
    <div className="page-content">
      <div className="surface-card incident-header">
        <div>
          <div className="muted-text">{incident?.id ?? "-"}</div>
          <h2>{incident?.title ?? "Loading incident..."}</h2>
          <div className={`badge ${severityBadgeTone(incident?.severity ?? "P3")}`}>
            {(incident?.severity ?? "P3").toUpperCase()} · {(incident?.state ?? "open").toUpperCase()}
          </div>
        </div>
        <div className="action-row">
          <button className="topbar-button ghost" type="button" onClick={handleApproveRCA}>
            {isRcaApproved ? "RCA Approved" : "Approve RCA"}
          </button>
          <button className="topbar-button" type="button" onClick={handleOpenRca}>
            View RCA
          </button>
        </div>
      </div>

      <div className="surface-card">
        <div className="incident-meta">
          <span className="meta-pill">Created: <strong>{incident ? new Date(incident.created_at).toLocaleString() : "-"}</strong></span>
          <span className="meta-pill">Updated: <strong>{incident ? new Date(incident.updated_at).toLocaleString() : "-"}</strong></span>
          <span className="meta-pill">Participants: <strong>{participants.length}</strong></span>
          <span className="meta-pill">Timeline Entries: <strong>{timelineEntries.length}</strong></span>
          <span className="meta-pill warning">RCA: <strong>{isRcaApproved ? "Approved" : "Pending"}</strong></span>
        </div>
      </div>

      <div className="surface-card">
        <div className="table-header">
          <div>
            <h3>Timing Management</h3>
            <div className="muted-text">Managed by IM · Click to record timing milestones</div>
          </div>
          <div className="action-row">
            <span className="badge blue">{timings.length} entries</span>
            <button className="topbar-button" type="button" onClick={() => handleRecordTiming("mttd")}>
              Start
            </button>
            <button className="topbar-button" type="button" onClick={() => handleRecordTiming("mttr")}>
              Log Time
            </button>
          </div>
        </div>
        <div className="card-grid four">
          {metricCards.map((metric) => (
            <div className={`stat-card ${metric.tone}`} key={metric.label}>
              <h3>{metric.label}</h3>
              <div className="stat-value">{metric.value ? metric.value : "-"}</div>
              <div className="muted-text">Time to {metric.label}</div>
            </div>
          ))}
        </div>
      </div>

      <div className="surface-card">
        <div className="table-header">
          <h3>Metrics</h3>
          <div className="action-row">
            {incident?.bridgeUrl ? (
              <a
                className="link-text"
                href={incident.bridgeUrl}
                target="_blank"
                rel="noopener noreferrer"
              >
                Join Teams Meeting
              </a>
            ) : (
              <span className="link-text">Join Teams Meeting</span>
            )}
            <span className="tag">On-Call: Incident Commander</span>
          </div>
        </div>
        <div className="card-grid four">
          {metricCards.map((metric) => (
            <div className="surface-card" key={metric.label}>
              <div className="trend-row">
                <strong>{metric.label}</strong>
              </div>
              <div className="trend-line" />
              <div className="trend-value">{metric.value}</div>
              <div className="muted-text">Live from timing records</div>
            </div>
          ))}
        </div>
      </div>

      <div className="split-grid">
        <div className="card-grid">
          <div className="surface-card">
            <h3 className="section-title">Highlights</h3>
            <ul className="timeline-list">
              {timelineEntries.length === 0 ? <li>No timeline entries yet.</li> : null}
              {timelineEntries.slice(0, 5).map((entry) => (
                <li key={entry.id}>
                  <strong>{new Date(entry.created_at).toLocaleTimeString()}</strong> {entry.content}
                </li>
              ))}
            </ul>
            <div className="action-row" style={{ marginTop: 10 }}>
              <input
                className="search-input"
                placeholder="Add timeline update"
                value={timelineText}
                onChange={(event) => setTimelineText(event.target.value)}
              />
              <button className="topbar-button" type="button" onClick={handleAddTimelineEntry}>
                Add
              </button>
            </div>
          </div>
          <div className="surface-card">
            <h3 className="section-title">Summary</h3>
            <p className="muted-text">
              {incident?.description || "No incident description available."}
            </p>
          </div>
          <div className="surface-card">
            <h3 className="section-title">Jira Link</h3>

            {incident?.jiraUrl ? (
              <a
                className="link-text"
                href={incident.jiraUrl}
                target="_blank"
                rel="noopener noreferrer"
              >
                {incident.jiraUrl}
              </a>
            ) : (
              <div className="link-text">No Jira linked</div>
            )}
          </div>
          <div className="surface-card rca-card">
            <div className="table-header">
              <h3>Root Cause Analysis</h3>
              <span className={`badge ${isRcaApproved ? "green" : "blue"}`}>
                {isRcaApproved ? "Approved" : "Pending"}
              </span>
            </div>
            <p className="muted-text">RCA state is synced with IM-core.</p>
            <div className="action-row">
              <button className="topbar-button primary" type="button" onClick={handleApproveRCA}>
                {isRcaApproved ? "Approved" : "Approve RCA"}
              </button>
              <button className="topbar-button" type="button" onClick={handleOpenRca}>View Full RCA</button>
              <button className="topbar-button" type="button">Share with Stakeholders</button>
            </div>
          </div>
        </div>

        <div className="card-grid">
          <div className="surface-card">
            <div className="table-header">
              <h3>Stakeholders</h3>
              <button className="topbar-button" type="button" onClick={handleAddParticipant}>+ Add People</button>
            </div>
            <div className="action-row" style={{ marginBottom: 10 }}>
              <input
                className="search-input"
                placeholder="Participant name"
                value={participantName}
                onChange={(event) => setParticipantName(event.target.value)}
              />
            </div>
            <div className="stakeholder-list">
              {participants.length === 0 ? <div><strong>No participants</strong><span className="muted-text">Add one</span></div> : null}
              {participants.map((participant) => (
                <div key={`${participant.participant_id}-${participant.joined_at}`}>
                  <strong>{participant.participant_id}</strong>
                  <span className="muted-text">{participant.role}</span>
                </div>
              ))}
            </div>
          </div>
          <div className="surface-card">
            <h3 className="section-title">Bridge Meeting</h3>
            <div className="muted-text">Meeting Link</div>
            <div className="link-text">{incident?.bridgeUrl || "Not set"}</div>
          </div>
          <div className="surface-card">
            <h3 className="section-title">URL</h3>
            {incident?.attachments?.length ? (
              incident.attachments.map((attachment) => (
                <div className="link-text" key={attachment}>{attachment}</div>
              ))
            ) : (
              <div className="muted-text">No attachments</div>
            )}
          </div>
          <div className="surface-card">
            <h3 className="section-title">Actions</h3>
            <div className="action-stack">
              <button className="topbar-button" type="button" onClick={() => setShowCloseCsoModal(true)}>
                Mark Resolved / Close CSO
              </button>
              <button className="topbar-button" type="button" onClick={handleEscalate}>Escalate to P1</button>
            </div>
          </div>
        </div>
      </div>
      {loading ? <div className="muted-text">Loading incident data...</div> : null}
      {message ? <div className="muted-text">{message}</div> : null}
      {showCloseCsoModal ? (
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
              <button className="topbar-button" type="button" onClick={() => setShowCloseCsoModal(false)}>
                Cancel
              </button>
              <button className="topbar-button primary" type="button" onClick={handleCloseCsoConfirm}>
                Confirm Close & Notify
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}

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
} from "../../services /incidents";
import { Incident } from "../../types/incident";
import { Participant } from "../../types/participant";
import { TimelineEntry, Timing } from "../../types/timeline";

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
  if (normalized === "P0" || normalized === "P1") {
    return "red";
  }
  if (normalized === "P2") {
    return "orange";
  }
  return "green";
}

export default function IncidentDetail() {
  const [incident, setIncident] = useState<Incident | null>(null);
  const [participants, setParticipants] = useState<Participant[]>([]);
  const [timelineEntries, setTimelineEntries] = useState<TimelineEntry[]>([]);
  const [timings, setTimings] = useState<Timing[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<string | null>(null);
  const [participantName, setParticipantName] = useState("");
  const [timelineText, setTimelineText] = useState("");
  const [isRcaApproved, setIsRcaApproved] = useState<boolean | null>(null);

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
      try {
        const list = await getIncidents();
        const selected = list[0] ?? null;
        if (!selected) {
          setIncident(null);
          return;
        }

        const [incidentData, participantData, timelineData, timingData, rcaData] = await Promise.all([
          getIncidentById(selected.id),
          listParticipants(selected.id),
          getTimeline(selected.id),
          getTimings(selected.id),
          getRCA(selected.id),
        ]);

        setIncident(incidentData);
        setParticipants(participantData);
        setTimelineEntries(timelineData);
        setTimings(timingData);
        setIsRcaApproved(Boolean(rcaData.approved_at));
      } catch {
        setMessage("Unable to sync incident details from IM-core.");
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
      const updated = await updateIncident(incident.id, { severity: "P1" });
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
              <div className="stat-value">{metric.value}</div>
              <div className="muted-text">Time to {metric.label}</div>
            </div>
          ))}
        </div>
      </div>

      <div className="surface-card">
        <div className="table-header">
          <h3>Metrics</h3>
          <div className="action-row">
            <span className="link-text">Join Teams Meeting</span>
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
            <div className="link-text">{incident?.jiraUrl || "No Jira linked"}</div>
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
            <div className="link-text">DASHBOARDS</div>
          </div>
          <div className="surface-card">
            <h3 className="section-title">Actions</h3>
            <div className="action-stack">
              <button className="topbar-button" type="button" onClick={() => handleRecordTiming("mtta")}>Manage Bridge</button>
              <button className="topbar-button" type="button" onClick={() => handleRecordTiming("mttm")}>Mark Resolved / Close CSO</button>
              <button className="topbar-button" type="button" onClick={handleEscalate}>Escalate to P1</button>
            </div>
          </div>
        </div>
      </div>
      {loading ? <div className="muted-text">Loading incident data...</div> : null}
      {message ? <div className="muted-text">{message}</div> : null}
    </div>
  );
}

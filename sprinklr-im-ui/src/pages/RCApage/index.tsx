import { useState } from "react";

const timeline = [
  { time: "1:00 PM", label: "Investigation", detail: "Search results returning incorrect data" },
  { time: "1:20 PM", label: "Investigation", detail: "Elasticsearch index found to be partially corrupt" },
  { time: "2:00 PM", label: "Mitigation", detail: "Full index rebuild initiated from source of truth" },
  { time: "4:00 PM", label: "Mitigation", detail: "Index rebuild complete, search accuracy verified" },
];

const actionItems = [
  {
    priority: "P1",
    title: "Increase alerting sensitivity for Search Service connection/latency thresholds",
    owner: "James Liu",
    due: "72h",
    status: "Open",
  },
  {
    priority: "P1",
    title: "Implement auto-scaling runbook for the affected component",
    owner: "Search Lead",
    due: "1 week",
    status: "Open",
  },
  {
    priority: "P2",
    title: "Conduct blameless post-mortem with all stakeholders",
    owner: "IM Lead",
    due: "48h",
    status: "Open",
  },
  {
    priority: "P2",
    title: "Review and update capacity planning for Search Service",
    owner: "Platform Team",
    due: "2 weeks",
    status: "In Progress",
  },
  {
    priority: "P3",
    title: "Update incident runbook documentation",
    owner: "On-call rotation",
    due: "1 week",
    status: "Open",
  },
];

const prevention = [
  "Enhance monitoring with proactive threshold tuning and anomaly detection",
  "Implement circuit breakers in the Search Service service layer",
  "Increase load testing frequency to catch capacity issues pre-deployment",
  "Establish a runbook for this class of failure with automated remediation steps",
  "Conduct quarterly chaos engineering exercises targeting this service",
];

type RCAPageProps = {
  incidentId?: string;
  onBackToIncident?: () => void;
};

export default function RCAPage({ incidentId, onBackToIncident }: RCAPageProps) {
  const [openSections, setOpenSections] = useState({
    summary: true,
    timeline: true,
    rootCause: true,
    impact: true,
    actions: true,
    prevention: true,
  });

  const activeIncidentId = incidentId ?? "INC-009";

  const toggleSection = (key: keyof typeof openSections) => {
    setOpenSections((prev) => ({ ...prev, [key]: !prev[key] }));
  };

  return (
    <div className="page-content rca-page">
      <div className="rca-topbar">
        <div className="rca-title">
          <span className="rca-badge">{activeIncidentId}</span>
          <h2>Root Cause Analysis</h2>
          <span className="badge orange">P2</span>
          <span className="rca-pill">AI-Generated Draft</span>
        </div>
        <div className="rca-actions">
          <button className="topbar-button primary" type="button">Full RCA</button>
          <button className="topbar-button" type="button">Summary</button>
          <button className="topbar-button" type="button">Copy</button>
          <button className="topbar-button primary" type="button">Share with Stakeholders</button>
        </div>
      </div>

      <div className="rca-hero">
        <div>
          <div className="rca-hero-meta">{activeIncidentId} · P2</div>
          <h3>Search Index Corruption</h3>
          <div className="rca-hero-tags">
            <span>Service: Search Service</span>
            <span>Team: Search</span>
            <span>Region: Global</span>
            <span>MTTD: 6m 10s</span>
            <span>MTTA: 9m 30s</span>
            <span>MTTM: 45m</span>
            <span>MTTR: 3h</span>
          </div>
        </div>
        <div className="rca-generated">
          <span>RCA Generated</span>
          <strong>Mar 31, 2025</strong>
          <span className="rca-pill">AI Draft v1</span>
        </div>
      </div>

      <div className={`rca-card ${openSections.summary ? "" : "collapsed"}`}>
        <button className="rca-card-header" type="button" onClick={() => toggleSection("summary")}
        >
          <span className="rca-dot" />
          Executive Summary
          <span className={`rca-chevron ${openSections.summary ? "open" : ""}`} />
        </button>
        <div className="rca-section-content">
          <p className="muted-text">
            On 1:00 PM, Mar 27, a P2 severity incident was detected affecting the Search Service. The
            incident, classified as "Search Index Corruption," impacted approximately 9,200 users across
            the Global region. The Search team responded and resolved the issue. Mean time to detect was
            6m 10s, with acknowledgement in 9m 30s and mitigation completed in 45m.
          </p>
        </div>
      </div>

      <div className={`rca-card ${openSections.timeline ? "" : "collapsed"}`}>
        <button className="rca-card-header" type="button" onClick={() => toggleSection("timeline")}
        >
          <span className="rca-dot warn" />
          Incident Timeline
          <span className={`rca-chevron ${openSections.timeline ? "open" : ""}`} />
        </button>
        <div className="rca-section-content">
          <div className="rca-timeline">
            {timeline.map((entry) => (
              <div className="rca-timeline-row" key={entry.time + entry.detail}>
                <div className="rca-time">{entry.time}</div>
                <div className="rca-timeline-content">
                  <span className="rca-tag">{entry.label}</span>
                  <span>{entry.detail}</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className={`rca-card ${openSections.rootCause ? "" : "collapsed"}`}>
        <button className="rca-card-header" type="button" onClick={() => toggleSection("rootCause")}
        >
          <span className="rca-dot danger" />
          Root Cause Analysis
          <span className={`rca-chevron ${openSections.rootCause ? "open" : ""}`} />
        </button>
        <div className="rca-section-content">
          <p className="muted-text">
            Initial analysis indicates the root cause was an index corruption in the search service layer
            triggered by configuration drift and a sudden traffic surge. Contributing factors include
            insufficient capacity headroom, overly conservative alert thresholds, and a missing circuit
            breaker on dependent service calls.
          </p>
          <div className="rca-alert">
            <strong>Contributing Factors</strong>
            <ul>
              <li>Insufficient capacity headroom in Search Service</li>
              <li>Alerting thresholds set too conservatively</li>
              <li>Missing circuit breaker on dependent service calls</li>
              <li>Lack of runbook for this failure mode</li>
            </ul>
          </div>
        </div>
      </div>

      <div className={`rca-card ${openSections.impact ? "" : "collapsed"}`}>
        <button className="rca-card-header" type="button" onClick={() => toggleSection("impact")}
        >
          <span className="rca-dot" />
          Impact Assessment
          <span className={`rca-chevron ${openSections.impact ? "open" : ""}`} />
        </button>
        <div className="rca-section-content">
          <div className="rca-impact">
            <div className="rca-impact-card danger">
              <div className="rca-impact-value">9,200</div>
              <div className="rca-impact-label">Users Impacted</div>
            </div>
            <div className="rca-impact-card">
              <div className="rca-impact-value">Global</div>
              <div className="rca-impact-label">Affected Region</div>
            </div>
            <div className="rca-impact-card success">
              <div className="rca-impact-value">3h</div>
              <div className="rca-impact-label">Resolution Time</div>
            </div>
          </div>
        </div>
      </div>

      <div className={`rca-card ${openSections.actions ? "" : "collapsed"}`}>
        <button className="rca-card-header" type="button" onClick={() => toggleSection("actions")}
        >
          <span className="rca-dot success" />
          Action Items
          <span className={`rca-chevron ${openSections.actions ? "open" : ""}`} />
        </button>
        <div className="rca-section-content">
          <div className="rca-action-list">
            {actionItems.map((item) => (
              <div className="rca-action-item" key={item.title}>
                <span className={`rca-priority ${item.priority.toLowerCase()}`}>{item.priority}</span>
                <div>
                  <div className="rca-action-title">{item.title}</div>
                  <div className="muted-text">Owner: {item.owner} · Due: {item.due}</div>
                </div>
                <span className={`rca-status ${item.status === "In Progress" ? "progress" : "open"}`}>
                  {item.status}
                </span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className={`rca-card ${openSections.prevention ? "" : "collapsed"}`}>
        <button className="rca-card-header" type="button" onClick={() => toggleSection("prevention")}
        >
          <span className="rca-dot" />
          Prevention & Improvements
          <span className={`rca-chevron ${openSections.prevention ? "open" : ""}`} />
        </button>
        <div className="rca-section-content">
          <div className="rca-prevention">
            {prevention.map((item, index) => (
              <div className="rca-prevention-row" key={item}>
                <span className="rca-prevention-index">{index + 1}</span>
                <span>{item}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className="rca-footer">
        <div>
          <strong>Ready to share this RCA?</strong>
          <div className="muted-text">3 stakeholders will receive the RCA report via email</div>
        </div>
        <div className="rca-footer-actions">
          <button className="topbar-button" type="button" onClick={onBackToIncident}>Back to Incident</button>
          <button className="topbar-button primary" type="button">Send to Stakeholders</button>
        </div>
      </div>
    </div>
  );
}
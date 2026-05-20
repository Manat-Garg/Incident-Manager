import { useEffect, useMemo, useState } from "react";
import { getIncidents } from "../../services/incidents";
import { Incident } from "../../types/incident";

type DashboardIncident = {
  id: string;
  title: string;
  displayId: string;   // public incident ID

  severity: string;
  status: string;
  service: string;
  team: string;
  startedAt: string;
  affectedUsers: string;
  info: string;
};

type IncidentApiBody = Incident & {
  display_id?: string;
  current_state?: string;
  service?: string;
  team?: string;

  assignment?: {
    team_id?: string;
  };

  affected_users?: number | string;
  affectedUsers?: number | string;

  metadata?: {
    affected_users?: number | string;
    affectedUsers?: number | string;
    service?: string;
    team?: string;
    incident_commander?: string;
    important_urls?: string[];
  };
};

function statusFromState(state: string): string {
  const normalized = state.toLowerCase().replace(/[\s_-]+/g, "");

  if (
    normalized === "open" ||
    normalized === "active"
  ) {
    return "Active";
  }

  if (
    normalized === "investigating" ||
    normalized === "mitigating" ||
    normalized === "inprogress"
  ) {
    return "Investigating";
  }

  if (
    normalized === "resolved" ||
    normalized === "closed"
  ) {
    return "Resolved";
  }

  return "Pending";
}

function infoFromStatus(status: string): string {
  return status === "Resolved" ? "Closed" : "Open";
}

function formatStartedAt(date: Date): string {
  if (Number.isNaN(date.getTime())) {
    return "-";
  }

  return date.toLocaleString("en-US", {
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
    month: "short",
    day: "numeric",
  });
}

function formatAffectedUsers(value: number): string {
  return value.toLocaleString("en-US");
}

function normalizeAffectedUsers(value: number | string | undefined): string {
  if (typeof value === "number") {
    return formatAffectedUsers(value);
  }

  if (typeof value === "string" && value.trim()) {
    const numericValue = Number(value);
    return Number.isNaN(numericValue) ? value : formatAffectedUsers(numericValue);
  }

  return "";
}

function toDashboardIncident(incident: Incident): DashboardIncident {
  const apiIncident = incident as IncidentApiBody;

  const status = statusFromState(
    apiIncident.current_state || ""
  );

  const affectedUsers = normalizeAffectedUsers(
    apiIncident.affected_users ??
    apiIncident.affectedUsers ??
    apiIncident.metadata?.affected_users ??
    apiIncident.metadata?.affectedUsers
  );

  return {
    id: apiIncident.id,
    title: apiIncident.title || "Untitled Incident",
    displayId:
      apiIncident.display_id ??
      "INC-UNKNOWN",

    severity: apiIncident.severity || "SEV3",

    status,

    service:
      apiIncident.service ??
      apiIncident.metadata?.service ??
      "-",

    team:
      apiIncident.team ??
      apiIncident.assignment?.team_id ??
      apiIncident.metadata?.team ??
      "-",

    startedAt: formatStartedAt(
      new Date(
        apiIncident.created_at ||
        apiIncident.updated_at
      )
    ),

    affectedUsers,

    info: infoFromStatus(status),
  };
}

type DashboardProps = {
  onSelectIncident?: (incidentId: string) => void;
};

function SummaryIcon({ type }: { type: "total" | "active" | "pending" | "resolved" }) {
  switch (type) {
    case "active":
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M13 2 L4 14 H11 L10 22 L20 9 H13 Z" fill="currentColor" />
        </svg>
      );
    case "pending":
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M12 4 A8 8 0 1 0 12 20 A8 8 0 1 0 12 4 Z" fill="none" stroke="currentColor" strokeWidth="2" />
          <path d="M12 8 V12 L15 14" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
        </svg>
      );
    case "resolved":
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M5 12 L10 17 L19 7" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    default:
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M4 12 C4 8 7 6 10 6 C11 3 14 2 17 4 C19 4 21 6 21 9 C22 10 22 13 20 14 C19 16 16 17 13 16 H9 C6 16 4 14 4 12 Z" fill="currentColor" />
        </svg>
      );
  }
}

function SearchIcon() {
  return (
    <svg viewBox="0 0 24 24" className="search-svg" aria-hidden="true">
      <circle cx="11" cy="11" r="7" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M16.5 16.5 L21 21" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}

export default function Dashboard({ onSelectIncident }: DashboardProps) {
  const [apiIncidents, setApiIncidents] = useState<Incident[]>([]);
  const [isLoadingIncidents, setIsLoadingIncidents] = useState(true);
  const [incidentLoadError, setIncidentLoadError] = useState<string | null>(null);

  useEffect(() => {
    let isMounted = true;

    async function fetchIncidents() {
      setIsLoadingIncidents(true);
      setIncidentLoadError(null);

      try {
        const nextIncidents = await getIncidents();
        if (isMounted) {
          setApiIncidents(nextIncidents);
        }
      } catch {
        if (isMounted) {
          setIncidentLoadError("Failed to load incidents");
          setApiIncidents([]);
        }
      } finally {
        if (isMounted) {
          setIsLoadingIncidents(false);
        }
      }
    }

    fetchIncidents();

    return () => {
      isMounted = false;
    };
  }, []);

  const incidents: DashboardIncident[] = apiIncidents.map(toDashboardIncident);

  const summary = useMemo(() => {
    const total = incidents.length;
    const active = incidents.filter((item) => item.status === "Active").length;
    const pending = incidents.filter((item) => item.status === "Pending").length;
    const resolved = incidents.filter((item) => item.status === "Resolved").length;
    return { total, active, pending, resolved };
  }, [incidents]);

  const [searchQuery, setSearchQuery] = useState("");
  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");

  const filteredIncidents = useMemo(() => {
    return incidents.filter((incident) => {
      const query = searchQuery.trim().toLowerCase();
      const matchesQuery =
        !query ||
        incident.displayId.toLowerCase().includes(query) ||
        incident.title.toLowerCase().includes(query) ||
        incident.service.toLowerCase().includes(query) ||
        incident.team.toLowerCase().includes(query);
      const matchesSeverity = severityFilter === "All" || incident.severity === severityFilter;
      const matchesStatus = statusFilter === "All" || incident.status === statusFilter;
      return matchesQuery && matchesSeverity && matchesStatus;
    });
  }, [incidents, searchQuery, severityFilter, statusFilter]);

  const severityBadgeColor = (severity: string) => {
    switch (severity?.toUpperCase()) {
      case "SEV0":
      case "SEV1":
        return "red";

      case "SEV2":
        return "orange";

      case "SEV3":
        return "green";

      case "SEV4":
        return "blue";

      default:
        return "blue";
    }
  };

  return (
    <div className="page-content dashboard">
      <div className="card-grid four story-card" data-depth="1.2">
        <div className="stat-card summary-card blue">
          <div className="summary-icon"><SummaryIcon type="total" /></div>
          <div className="summary-value">{summary.total}</div>
          <div className="summary-label">Total Incidents</div>
        </div>
        <div className="stat-card summary-card red">
          <div className="summary-icon"><SummaryIcon type="active" /></div>
          <div className="summary-value">{summary.active}</div>
          <div className="summary-label">Active</div>
        </div>
        <div className="stat-card summary-card purple">
          <div className="summary-icon"><SummaryIcon type="pending" /></div>
          <div className="summary-value">{summary.pending}</div>
          <div className="summary-label">Pending</div>
        </div>
        <div className="stat-card summary-card green">
          <div className="summary-icon"><SummaryIcon type="resolved" /></div>
          <div className="summary-value">{summary.resolved}</div>
          <div className="summary-label">Resolved</div>
        </div>
      </div>

      <div className="story-card" data-depth="1.35">
        <div className="section-header">
          <h3>Trends</h3>
          <button className="link-button" type="button">View all metrics -&gt;</button>
        </div>
        <div className="card-grid four">
          {[
            { label: "MTTD", value: "6m 2s", trend: "-8%", tone: "blue" },
            { label: "MTTA", value: "8m 24s", trend: "-8%", tone: "purple" },
            { label: "MTTM", value: "31m", trend: "-11%", tone: "orange" },
            { label: "MTTR", value: "1h 12m", trend: "-5%", tone: "green" },
          ].map((trend) => (
            <div className={`trend-card ${trend.tone}`} key={trend.label}>
              <div className="trend-header">
                <span className="trend-label">{trend.label}</span>
                <span className="trend-change">{trend.trend}</span>
              </div>
              <svg viewBox="0 0 140 36" className="trend-line" aria-hidden="true">
                <path
                  d="M0 26 C20 20, 30 22, 50 20 S90 16, 110 18 S130 20, 140 14"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                />
              </svg>
              <div className="trend-value">{trend.value}</div>
              <div className="muted-text">Avg {trend.label} · last 30 days</div>
            </div>
          ))}
        </div>
      </div>

      <div className="story-card" data-depth="1.5">
        <div className="section-header">
          <div>
            <h3>Ongoing Incidents</h3>
            <div className="muted-text">
              {isLoadingIncidents
                ? "Loading incidents..."
                : incidentLoadError ?? `${filteredIncidents.length} incidents · Click any row to view details`}
            </div>
          </div>
          <div className="filter-row">
            <label className="search-field">
              <SearchIcon />
              <input
                className="search-input"
                placeholder="Search incidents..."
                value={searchQuery}
                onChange={(event) => setSearchQuery(event.target.value)}
              />
            </label>
            <select
              className="filter-select"
              value={severityFilter}
              onChange={(event) => setSeverityFilter(event.target.value)}
            >
              <option value="All">All Severity</option>
              <option value="SEV1">SEV1</option>
              <option value="SEV2">SEV2</option>
              <option value="SEV3">SEV3</option>
              <option value="SEV4">SEV4</option>
            </select>
            <select
              className="filter-select"
              value={statusFilter}
              onChange={(event) => setStatusFilter(event.target.value)}
            >
              <option value="All">All Status</option>
              <option value="Active">Active</option>
              <option value="Investigating">Investigating</option>
              <option value="Resolved">Resolved</option>
              <option value="Pending">Pending</option>
            </select>
          </div>
        </div>

        <div className="table-card">
          <table className="table incidents-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Title</th>
                <th>Severity</th>
                <th>Status</th>
                <th>Service</th>
                <th>Team</th>
                <th>Started At</th>
                <th>Affected Users</th>
                <th>Info</th>
              </tr>
            </thead>
            <tbody>
              {isLoadingIncidents && (
                <tr>
                  <td className="muted-text" colSpan={9}>Loading incidents...</td>
                </tr>
              )}
              {!isLoadingIncidents && filteredIncidents.length === 0 && (
                <tr>
                  <td className="muted-text" colSpan={9}>{incidentLoadError ?? "No incidents found."}</td>
                </tr>
              )}
              {!isLoadingIncidents && filteredIncidents.map((incident) => (
                <tr
                  key={incident.id}
                  role="button"
                  tabIndex={0}
                  onClick={() => onSelectIncident?.(incident.id)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      onSelectIncident?.(incident.id);
                    }
                  }}
                >
                  <td className="muted-text">{incident.displayId}</td>
                  <td><strong>{incident.title}</strong></td>
                  <td>
                    <span className={`badge ${severityBadgeColor(incident.severity)}`}>{incident.severity}</span>
                  </td>
                  <td>
                    <span className="status-pill">
                      <span className={`status-dot ${incident.status.toLowerCase()}`} />
                      {incident.status}
                    </span>
                  </td>
                  <td className="muted-text">{incident.service}</td>
                  <td className="muted-text">{incident.team}</td>
                  <td className="muted-text">{incident.startedAt}</td>
                  <td>{incident.affectedUsers || "-"}</td>
                  <td>
                    <span className={`info-pill ${incident.info.toLowerCase()}`}>{incident.info}</span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

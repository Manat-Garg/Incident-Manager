import { useEffect, useMemo, useState } from "react";
import { getCustomerIncidentHistory } from "../../../services /incidents";
import { CustomerIncident } from "../../../types/incident";

type CustomerDetailProps = {
  customerName: string;
};

function toCustomerId(name: string): string {
  return name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/(^-|-$)/g, "");
}

function getBadgeByState(state: string): "red" | "orange" | "green" | "blue" {
  const normalized = state.toLowerCase();
  if (normalized === "resolved" || normalized === "closed") {
    return "green";
  }
  if (normalized === "investigating" || normalized === "mitigating") {
    return "orange";
  }
  if (normalized === "open") {
    return "red";
  }
  return "blue";
}

function getBadgeBySeverity(severity: string): "red" | "orange" | "green" {
  const normalized = severity.toUpperCase();
  if (normalized === "P0" || normalized === "P1") {
    return "red";
  }
  if (normalized === "P2") {
    return "orange";
  }
  return "green";
}

function formatStateLabel(state: string): string {
  return state.replace(/_/g, " ").replace(/\b\w/g, (ch) => ch.toUpperCase());
}

export default function CustomerDetail({ customerName }: CustomerDetailProps) {
  const [incidents, setIncidents] = useState<CustomerIncident[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [severity, setSeverity] = useState("all");
  const [state, setState] = useState("all");

  useEffect(() => {
    async function fetchData() {
      setLoading(true);
      setError(null);
      try {
        const data = await getCustomerIncidentHistory(toCustomerId(customerName), {
          severity: severity === "all" ? undefined : severity,
          state: state === "all" ? undefined : state,
        });
        setIncidents(data);
      } catch {
        setError("Failed to load customer incident history from IM-core.");
      } finally {
        setLoading(false);
      }
    }

    fetchData();
  }, [customerName, severity, state]);

  const visibleIncidents = useMemo(() => {
    const normalizedQuery = query.trim().toLowerCase();
    if (!normalizedQuery) {
      return incidents;
    }

    return incidents.filter(
      (incident) =>
        incident.id.toLowerCase().includes(normalizedQuery) ||
        incident.title.toLowerCase().includes(normalizedQuery)
    );
  }, [incidents, query]);

  const totalCount = incidents.length;
  const activeCount = incidents.filter((incident) => {
    const normalized = incident.state.toLowerCase();
    return normalized !== "resolved" && normalized !== "closed";
  }).length;
  const investigatingCount = incidents.filter(
    (incident) => incident.state.toLowerCase() === "investigating"
  ).length;
  const resolvedCount = incidents.filter((incident) => {
    const normalized = incident.state.toLowerCase();
    return normalized === "resolved" || normalized === "closed";
  }).length;

  const latestOpenIncident = visibleIncidents.find((incident) => {
    const normalized = incident.state.toLowerCase();
    return normalized !== "resolved" && normalized !== "closed";
  });

  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>{customerName}</h1>
          <p>Customer incident history synced with IM-core</p>
        </div>
      </header>

      <div className="card-grid five">
        <div className="stat-card blue">
          <h3>Total Incidents</h3>
          <div className="stat-value">{totalCount}</div>
        </div>
        <div className="stat-card red">
          <h3>Active</h3>
          <div className="stat-value">{activeCount}</div>
        </div>
        <div className="stat-card orange">
          <h3>Investigating</h3>
          <div className="stat-value">{investigatingCount}</div>
        </div>
        <div className="stat-card purple">
          <h3>Filtered</h3>
          <div className="stat-value">{visibleIncidents.length}</div>
        </div>
        <div className="stat-card green">
          <h3>Resolved</h3>
          <div className="stat-value">{resolvedCount}</div>
        </div>
      </div>

      <div className="table-card">
        <div className="table-header">
          <h3>Recent Incidents</h3>
          <div className="table-controls">
            <input
              className="search-input"
              placeholder="Search incidents..."
              value={query}
              onChange={(event) => setQuery(event.target.value)}
            />
            <select
              className="search-input"
              value={severity}
              onChange={(event) => setSeverity(event.target.value)}
            >
              <option value="all">All Severity</option>
              <option value="P0">P0</option>
              <option value="P1">P1</option>
              <option value="P2">P2</option>
              <option value="P3">P3</option>
              <option value="P4">P4</option>
            </select>
            <select className="search-input" value={state} onChange={(event) => setState(event.target.value)}>
              <option value="all">All Status</option>
              <option value="open">Open</option>
              <option value="investigating">Investigating</option>
              <option value="mitigating">Mitigating</option>
              <option value="resolved">Resolved</option>
              <option value="closed">Closed</option>
            </select>
          </div>
        </div>
        {error ? <div className="muted-text" style={{ padding: "12px 18px" }}>{error}</div> : null}
        <table className="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Title</th>
              <th>Severity</th>
              <th>Status</th>
              <th>Started At</th>
              <th>Updated At</th>
              <th>Attachments</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={7}>Loading incidents...</td>
              </tr>
            ) : null}
            {!loading && visibleIncidents.length === 0 ? (
              <tr>
                <td colSpan={7}>No incidents found for this customer.</td>
              </tr>
            ) : null}
            {!loading
              ? visibleIncidents.map((incident) => (
                  <tr key={incident.id}>
                    <td>{incident.id}</td>
                    <td>{incident.title}</td>
                    <td>
                      <span className={`badge ${getBadgeBySeverity(incident.severity)}`}>
                        {incident.severity.toUpperCase()}
                      </span>
                    </td>
                    <td>
                      <span className={`badge ${getBadgeByState(incident.state)}`}>
                        {formatStateLabel(incident.state)}
                      </span>
                    </td>
                    <td>{new Date(incident.created_at).toLocaleString()}</td>
                    <td>{new Date(incident.updated_at).toLocaleString()}</td>
                    <td>{incident.attachments.length}</td>
                  </tr>
                ))
              : null}
          </tbody>
        </table>
      </div>

      <div className="surface-card">
        <div className="table-header">
          <h3>CSO History</h3>
          <span className="muted-text">{totalCount} total CSOs</span>
        </div>
        <div className="cso-history-card">
          <div>
            <span className="badge red">Active CSOs</span>
            <div className="muted-text">{activeCount} open</div>
          </div>
          <div className="history-row">
            <div>
              <strong>{latestOpenIncident?.id ?? "No open incidents"}</strong>
              <div className="muted-text">
                {latestOpenIncident
                  ? `${latestOpenIncident.title} · ${formatStateLabel(latestOpenIncident.state)}`
                  : "All incidents are resolved/closed"}
              </div>
            </div>
            <button className="topbar-button ghost" type="button">RCA</button>
          </div>
        </div>
      </div>
    </div>
  );
}